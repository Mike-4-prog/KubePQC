package mesh

import (
	"slices"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
)

func TestPodProxyNames(t *testing.T) {
	always := corev1.ContainerRestartPolicyAlways
	pod := corev1.PodSpec{
		Containers:     []corev1.Container{{Name: "app"}, {Name: "istio-proxy"}},
		InitContainers: []corev1.Container{{Name: "linkerd-proxy"}, {Name: "istio-init"}},
	}
	if got := Proxies(pod); !slices.Equal(got, []string{Istio}) {
		t.Fatal(got)
	}
	pod.InitContainers[0].RestartPolicy = &always
	if got := Proxies(pod); !slices.Equal(got, []string{Istio, Linkerd}) {
		t.Fatal(got)
	}
	pod.Containers[1].Name = "linkerd-proxy"
	if got := Proxies(pod); !slices.Equal(got, []string{Linkerd}) {
		t.Fatal(got)
	}
	if got := Proxies(corev1.PodSpec{}); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestRouteInput(t *testing.T) {
	const sample = `{"version":"v1alpha1","namespace":"shop","mesh":"istio","clientPod":"a","serverPod":"b","tlsVersion":"1.3","groupId":4588,"mutualTLS":true,"requestSucceeded":true,"observedAt":"2026-01-02T03:04:05Z"}`
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	other := strings.ReplaceAll(sample, "shop", "orders")
	both := "[" + sample + "," + other + "]"
	routes, err := Decode(strings.NewReader(both), "", now)
	if err != nil || len(routes) != 2 || routes[0].Group() != "X25519MLKEM768" || !routes[0].MLKEM() || routes[1].Namespace != "orders" {
		t.Fatal(routes, err)
	}
	for _, bad := range []string{"", "null", "[]", "{}", sample + sample, sample + "!", both, other,
		"[" + strings.Repeat(sample+",", 512) + sample + "]", sample + strings.Repeat(" ", 1<<20),
		strings.Replace(sample, "{", `{"raw":"sensitive",`, 1),
		strings.Replace(sample, "istio", "other", 1),
		strings.Replace(sample, "v1alpha1", "v2", 1),
		strings.Replace(sample, "1.3", "1.2", 1),
		strings.Replace(sample, `"b"`, `"a"`, 1),
		strings.Replace(sample, `"b"`, `"bad/name"`, 1),
		strings.Replace(sample, "4588", "65536", 1),
		strings.Replace(sample, "4588", "0", 1),
		strings.Replace(sample, "2026", "2027", 1),
		strings.Replace(sample, "true", "false", 1),
		strings.Replace(sample, `"requestSucceeded":true`, `"requestSucceeded":false`, 1),
	} {
		routes, err := Decode(strings.NewReader(bad), "shop", now)
		if err == nil || len(routes) > 0 || strings.Contains(err.Error(), "sensitive") {
			t.Fatalf("did not reject invalid input safely (size %d)", len(bad))
		}
	}
}

func TestGroupMapping(t *testing.T) {
	for _, tt := range []struct {
		id    uint16
		group string
		mlkem bool
	}{
		{4587, "SecP256r1MLKEM768", true},
		{4588, "X25519MLKEM768", true},
		{4589, "SecP384r1MLKEM1024", true},
		{514, "MLKEM1024", true},
		{29, "X25519", false},
		{25497, "", false}, // Obsolete Kyber draft.
		{65535, "", false},
	} {
		r := Route{GroupID: tt.id}
		if r.Group() != tt.group || r.MLKEM() != tt.mlkem {
			t.Errorf("group %d: %s %t", tt.id, r.Group(), r.MLKEM())
		}
	}
}
