package main

import (
	"fmt"
	"os"
	"time"

	"github.com/jasperjumelet/kubepqc/internal/mesh"
	corev1 "k8s.io/api/core/v1"
)

func proxyFindings(pod *corev1.Pod) []finding {
	var findings []finding
	for _, name := range mesh.Proxies(pod.Spec) {
		findings = append(findings, finding{
			Target: "pod/" + pod.Namespace + "/" + pod.Name, Source: "service-mesh", Mesh: name,
			Classification: meshObserved, Severity: "info",
			Reasons: []string{name + "-proxy configured. Pod configuration alone cannot establish mTLS or a negotiated group"},
		})
	}
	return findings
}

func readRoutes(path, namespace string) ([]finding, error) {
	input := os.Stdin
	if path != "-" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		input = f
	}
	routes, err := mesh.Decode(input, namespace, time.Now())
	if err != nil {
		return nil, err
	}
	findings := make([]finding, 0, len(routes))
	for _, r := range routes {
		selected := r.Group()
		if selected == "" {
			selected = fmt.Sprintf("unrecognized group %d", r.GroupID)
		}
		findings = append(findings, finding{
			Target: fmt.Sprintf("%s/%s → %s/%s", r.Namespace, r.ClientPod, r.Namespace, r.ServerPod),
			Source: "mesh-route", Mesh: r.Mesh, MeshRoute: &r, Classification: meshObserved, Severity: "info",
			TLSVersion: "TLS 1.3", NegotiatedGroup: r.Group(),
			Reasons: []string{
				fmt.Sprintf("Imported %s mTLS sample at %s selected %s", r.Mesh, r.ObservedAt.UTC().Format(time.RFC3339), selected),
				"Fallback, certificate algorithms and other routes were not measured",
			},
		})
	}
	return findings, nil
}
