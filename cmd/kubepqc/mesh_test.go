package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jasperjumelet/kubepqc/internal/evidence"
	"github.com/jasperjumelet/kubepqc/internal/mesh"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestProxyConfigurationIsNotNegotiation(t *testing.T) {
	for _, name := range []string{"istio", "linkerd"} {
		pod := corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "lab"},
			Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: name + "-proxy"}}}}
		r := buildReport(proxyFindings(&pod))
		if r.Score != nil || r.Summary.MeshObserved != 1 || len(r.Findings) != 1 {
			t.Fatal(r.Summary)
		}
		f := r.Findings[0]
		if f.Mesh != name || f.MeshRoute != nil || f.Evidence[0].State != evidence.Configured || f.Resource.Kind != "pod" || f.Resource.Namespace != "lab" || f.PQC.Status != "inventory-only" || f.NegotiatedGroup != "" {
			t.Fatal(f)
		}
	}
}

func TestImportedRoutesDoNotCertifyEndpoints(t *testing.T) {
	observed := time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)
	input := mesh.Route{Version: mesh.Version, Mesh: mesh.Linkerd, Namespace: "lab", ClientPod: "cli", ServerPod: "api",
		TLSVersion: "1.3", ObservedAt: observed, MutualTLS: true, RequestSucceeded: true}
	path := filepath.Join(t.TempDir(), "routes.json")
	cfg := dashboardConfig{Namespace: "lab", MeshEvidence: path}
	for _, tt := range []struct {
		group  uint16
		status string
		checks int
	}{
		{4588, "discovered", 1}, {29, "not-observed", 0}, {65000, "unknown", 0},
	} {
		input.GroupID = tt.group
		raw, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		r := runScan(t.Context(), cfg)
		if !r.Scope.MeshEvidence || r.Scope.Namespace != "lab" || r.Score != nil || r.Readiness.EligiblePaths != 0 || len(r.Findings) != 1 || r.NamespaceReadiness["lab"].Score != nil || len(r.Scan.Issues) > 0 {
			t.Fatal(r)
		}
		f := r.Findings[0]
		if f.Source != "mesh-route" || f.Mesh != mesh.Linkerd || f.Classification != meshObserved || f.MeshRoute == nil ||
			f.Resource.Namespace != "lab" || f.PQC.Status != tt.status || len(f.PQC.Checks) != tt.checks ||
			f.PQC.ModuleValidation != "unknown" || f.NegotiatedGroup != input.Group() || f.CertTrusted != nil ||
			f.HybridKEXRequired != nil || f.HybridKEXSupported != nil || f.ClassicalKEXFallback != nil || f.TLS12Fallback != nil ||
			len(f.Evidence) != 1 || f.Evidence[0].State != evidence.Negotiated || !f.Evidence[0].ObservedAt.Equal(observed) {
			t.Fatal(f)
		}
	}
	if err := os.WriteFile(path, []byte(`{"raw":"sensitive"}`), 0600); err != nil {
		t.Fatal(err)
	}
	r := runScan(t.Context(), cfg)
	raw, err := json.Marshal(r)
	if err != nil || len(r.Findings) != 0 || len(r.Scan.Issues) != 1 || strings.Contains(string(raw), "sensitive") {
		t.Fatal("invalid import leaked input or retained a previous finding")
	}
}

func TestMeshHistoryIsolation(t *testing.T) {
	seen := map[string]bool{}
	for _, cfg := range []dashboardConfig{
		{Discover: true},
		{MeshEvidence: "routes.json"},
		{MeshEvidence: "other.json"},
		{Discover: true, MeshEvidence: "routes.json"},
		{Discover: true, MeshEvidence: "routes.json", Namespace: "shop"},
		{Discover: true, MeshEvidence: "routes.json", Scan: scanConfig{IncludeSecrets: true}},
	} {
		scope := cfg.historyNamespace()
		if seen[scope] {
			t.Fatalf("shared scope %q", scope)
		}
		seen[scope] = true
	}
}
