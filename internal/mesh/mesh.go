// Package mesh keeps proxy enrollment separate from observed route metadata.
// It never connects to admin ports, reads credentials or processes packet data.
package mesh

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/jasperjumelet/kubepqc/internal/tlsprobe"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/validation"
)

const (
	Istio   = "istio"
	Linkerd = "linkerd"
	Version = "v1alpha1"
)

// Proxies counts each implementation once. A one-shot init container is
// insufficient evidence of a configured proxy, even if its name matches.
func Proxies(spec corev1.PodSpec) []string {
	seen := map[string]bool{}
	for _, c := range spec.Containers {
		seen[c.Name] = true
	}
	for _, c := range spec.InitContainers {
		if c.RestartPolicy != nil && *c.RestartPolicy == corev1.ContainerRestartPolicyAlways {
			seen[c.Name] = true
		}
	}
	var found []string
	for _, name := range []string{Istio, Linkerd} {
		if seen[name+"-proxy"] {
			found = append(found, name)
		}
	}
	return found
}

// Route is a point-in-time account from a trusted local collector, not an
// attestation. Never reuse these fields for the Service readiness calculation.
type Route struct {
	Version          string    `json:"version"`
	Mesh             string    `json:"mesh"`
	Namespace        string    `json:"namespace"`
	ClientPod        string    `json:"clientPod"`
	ServerPod        string    `json:"serverPod"`
	ObservedAt       time.Time `json:"observedAt"`
	TLSVersion       string    `json:"tlsVersion"`
	GroupID          uint16    `json:"groupId"`
	RequestSucceeded bool      `json:"requestSucceeded"`
	MutualTLS        bool      `json:"mutualTLS"`
}

func (r Route) Group() string {
	id := tls.CurveID(r.GroupID)
	switch id {
	case tls.X25519, tls.CurveP256, tls.CurveP384, tls.CurveP521:
		return id.String()
	case tlsprobe.MLKEM1024:
		return "MLKEM1024"
	}
	return tlsprobe.HybridName(id)
}

func (r Route) MLKEM() bool {
	id := tls.CurveID(r.GroupID)
	return tlsprobe.HybridName(id) != "" || id == tlsprobe.MLKEM1024
}

func (r Route) valid(namespace string, now time.Time) bool {
	return r.Version == Version && (r.Mesh == Istio || r.Mesh == Linkerd) &&
		(namespace == "" || namespace == r.Namespace) && len(validation.IsDNS1123Label(r.Namespace)) == 0 &&
		len(validation.IsDNS1123Subdomain(r.ClientPod)) == 0 && len(validation.IsDNS1123Subdomain(r.ServerPod)) == 0 &&
		r.ClientPod != r.ServerPod && !r.ObservedAt.IsZero() && !r.ObservedAt.After(now.Add(time.Minute)) &&
		r.TLSVersion == "1.3" && r.GroupID != 0 && r.RequestSucceeded && r.MutualTLS
}

// Decode accepts one object or a bounded set. Reject invalid or out-of-scope
// data as a whole. Never echo untrusted input or decoder errors.
func Decode(reader io.Reader, namespace string, now time.Time) ([]Route, error) {
	const limit = 1 << 20
	invalid := errors.New("invalid or out-of-scope mesh evidence")
	raw, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil || len(raw) > limit {
		return nil, invalid
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, invalid
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var routes []Route
	if raw[0] == '{' {
		routes = make([]Route, 1)
		err = decoder.Decode(&routes[0])
	} else {
		err = decoder.Decode(&routes)
	}
	if err != nil || len(routes) == 0 || len(routes) > 512 || decoder.Decode(new(any)) != io.EOF {
		return nil, invalid
	}
	for _, r := range routes {
		if !r.valid(namespace, now) {
			return nil, invalid
		}
	}
	return routes, nil
}
