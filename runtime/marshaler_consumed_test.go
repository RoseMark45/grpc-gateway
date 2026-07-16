package runtime

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestUnmarshalRequestMarshaler_ConsumedBody(t *testing.T) {
	// Create a request with Content-Length > 0 but an empty/consumed body.
	r, err := http.NewRequest("POST", "/", bytes.NewReader([]byte{}))
	if err != nil {
		t.Fatalf("http.NewRequest() failed: %v", err)
	}
	r.ContentLength = 10 // Simulate Content-Length > 0

	var v struct{}
	err = UnmarshalRequestMarshaler(&JSONBuiltin{}, r, &v)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected gRPC status error, got %T: %v", err, err)
	}
	if st.Code() != codes.InvalidArgument {
		t.Errorf("expected code %v, got %v", codes.InvalidArgument, st.Code())
	}
	if st.Message() != "request body is empty or already consumed" {
		t.Errorf("expected message %q, got %q", "request body is empty or already consumed", st.Message())
	}
}

func TestUnmarshalRequestMarshaler_NormalBody(t *testing.T) {
	// Create a request with Content-Length > 0 and a valid body.
	r, err := http.NewRequest("POST", "/", bytes.NewReader([]byte("{}")))
	if err != nil {
		t.Fatalf("http.NewRequest() failed: %v", err)
	}
	r.ContentLength = 2

	var v struct{}
	err = UnmarshalRequestMarshaler(&JSONBuiltin{}, r, &v)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
