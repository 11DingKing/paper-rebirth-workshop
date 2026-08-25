package observability

import (
	"context"
	"testing"
)

func TestRequestIDContext(t *testing.T) {
	ctx := WithRequestID(context.Background(), "req-1")
	if RequestID(ctx) != "req-1" {
		t.Fatal("request id lost")
	}
	if RequestID(context.Background()) != "" {
		t.Fatal("empty context has id")
	}
}
func TestLogger(t *testing.T) {
	if Logger() == nil {
		t.Fatal("logger nil")
	}
}
