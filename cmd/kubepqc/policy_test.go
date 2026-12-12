package main

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/dynamic/fake"
)

func TestNamespacePolicyAuditIsolation(t *testing.T) {
	var policies []runtime.Object
	for _, ns := range []string{"shop", "shop-dev", "empty"} {
		policies = append(policies, &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": "security.kubepqc.io/v1alpha1",
			"kind":       "PQCTransportPolicy",
			"metadata":   map[string]any{"namespace": ns, "name": "strict", "generation": int64(2)},
			"spec":       map[string]any{},
		}})
	}
	client := fake.NewSimpleDynamicClient(runtime.NewScheme(), policies...)
	yes, no := true, false
	findings := []finding{
		{Source: "service/shop/api", Target: "api.shop:443", HybridKEXSupported: &yes, ClassicalKEXFallback: &no, TLS12Fallback: &no},
		{Source: "ingress/shop-dev/web", Target: "dev.example:443", HybridKEXSupported: &yes, ClassicalKEXFallback: &yes, TLS12Fallback: &no},
		{Source: "service-mesh", Target: "pod/empty/web", Classification: meshObserved},
		{Source: "mesh-route", Target: "empty/web → empty/api", Classification: meshObserved},
		{Source: "explicit-endpoint", Target: "api.empty:443", HybridKEXSupported: &yes, ClassicalKEXFallback: &no, TLS12Fallback: &no},
	}
	ctx := t.Context()
	check := func(ns, want string) {
		t.Helper()
		p, err := client.Resource(pqcTransportPolicyGVR).Namespace(ns).Get(ctx, "strict", metav1.GetOptions{})
		if err != nil {
			t.Fatal(err)
		}
		phase, _, _ := unstructured.NestedString(p.Object, "status", "phase")
		generation, _, _ := unstructured.NestedInt64(p.Object, "status", "observedGeneration")
		if phase != want || generation != p.GetGeneration() {
			t.Fatalf("%s: phase=%s generation=%d, want %s generation=2", ns, phase, generation, want)
		}
	}
	if err := reconcilePQCTransportPolicies(ctx, client, "", findings, false); err != nil {
		t.Fatal(err)
	}
	check("shop", "Compliant")
	check("shop-dev", "NonCompliant")
	check("empty", "NoTargets")

	if err := reconcilePQCTransportPolicies(ctx, client, "shop", findings, true); err != nil {
		t.Fatal(err)
	}
	check("shop", "Unknown")
	check("shop-dev", "NonCompliant")
}
