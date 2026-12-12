// kubepqc-tls-demo is a test-only TLS server with selectable KEX profiles.
// Certificate authentication is independent of the chosen profile.
package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"
)

// buildVersion is set from version.txt by the release build.
var buildVersion = "dev"

func main() {
	var listen, certFile, keyFile string
	var hybridRequired, classicalOnly bool
	flag.StringVar(&listen, "listen", ":8443", "listen address")
	flag.StringVar(&certFile, "tls-cert", "/etc/tls/tls.crt", "PEM certificate path")
	flag.StringVar(&keyFile, "tls-key", "/etc/tls/tls.key", "PEM private key path")
	flag.BoolVar(&hybridRequired, "hybrid-required", false, "reject classical-only TLS 1.3 key exchange")
	flag.BoolVar(&classicalOnly, "classical-only", false, "allow TLS 1.2 and classical TLS 1.3 only (tutorial)")
	flag.Parse()

	if classicalOnly && hybridRequired {
		log.Fatal("choose either --classical-only or --hybrid-required")
	}
	certificate, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		log.Fatalf("load certificate: %v", err)
	}
	config := demoTLSConfig(classicalOnly, hybridRequired)
	config.Certificates = []tls.Certificate{certificate}
	server := &http.Server{
		Addr:              listen,
		ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = fmt.Fprintln(w, "KubePQC TLS demo")
		}),
		TLSConfig: config,
	}
	log.Printf("TLS demo listening on %s", listen)
	log.Fatal(server.ListenAndServeTLS("", ""))
}

func demoTLSConfig(classicalOnly, hybridRequired bool) *tls.Config {
	config := &tls.Config{
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: []tls.CurveID{tls.X25519MLKEM768, tls.X25519, tls.CurveP256},
	}
	switch {
	case hybridRequired:
		config.CurvePreferences = []tls.CurveID{tls.X25519MLKEM768}
	case classicalOnly:
		config.MinVersion = tls.VersionTLS12
		config.CurvePreferences = []tls.CurveID{tls.X25519, tls.CurveP256}
	}
	return config
}
