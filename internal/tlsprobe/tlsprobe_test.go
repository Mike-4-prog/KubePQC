package tlsprobe

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
)

func TestOnlyExplicitOfferRejectionYieldsFalse(t *testing.T) {
	for _, e := range []error{context.DeadlineExceeded, context.Canceled, io.EOF, errors.New("timeout"), &net.OpError{Op: "remote error", Err: errors.New("tls: internal error")}} {
		if Result(e) != nil {
			t.Errorf("%v was treated as conclusive", e)
		}
	}
	if v := Result(nil); v == nil || !*v {
		t.Fatal("acceptance not recorded")
	}
	for _, msg := range []string{"tls: protocol version not supported", "tls: handshake failure"} {
		if v := Result(&net.OpError{Op: "remote error", Err: errors.New(msg)}); v == nil || *v {
			t.Fatal(msg)
		}
	}
}
