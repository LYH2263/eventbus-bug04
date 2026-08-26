package eventbus_test

import (
	"context"
	"testing"
	"time"

	"github.com/LYH2263/go-eventbus"
)

func TestBug04_RouterMatchesWildcard(t *testing.T) {
	h := eventbus.New()
	defer h.Close()
	done := make(chan struct{})
	_, err := h.Subscribe(context.Background(), "orders/#", func(e *eventbus.Envelope) error {
		close(done)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = h.Publish(context.Background(), "orders/created", []byte("evt"))
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("wildcard subscriber not invoked for orders/created")
	}
}
