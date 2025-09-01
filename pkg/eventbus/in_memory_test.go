package eventbus

import (
	"context"
	"fmt"
	"log/slog"
	"testing"
	"time"
)

func TestInMemory_Publish(t *testing.T) {
	ctx := t.Context()
	bus := NewInMemory(ctx)

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	topic := "test-topic"
	payload := "test-payload"

	events, err := bus.Sub(ctx, topic)
	if err != nil {
		t.Fatalf("Failed to subscribe to topic: %v", err)
	}

	bus.Pub(topic, payload)

	select {
	case event := <-events:
		if event.Topic != topic {
			t.Errorf("Expected topic %s, got %s", topic, event.Topic)
		}
		if event.Payload != payload {
			t.Errorf("Expected payload %v, got %v", payload, event.Payload)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for event")
	}
}

func TestInMemory_Unsubscribe(t *testing.T) {
	ctx := t.Context()
	bus := NewInMemory(ctx)

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	topic := "test-topic"
	payload := "test-payload"

	events, err := bus.Sub(ctx, topic)
	if err != nil {
		t.Fatalf("Failed to subscribe to topic: %v", err)
	}

	bus.Pub(topic, payload)

	select {
	case event := <-events:
		if event.Topic != topic {
			t.Errorf("Expected topic %s, got %s", topic, event.Topic)
		}
		if event.Payload != payload {
			t.Errorf("Expected payload %v, got %v", payload, event.Payload)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for event")
	}
	cancel()

	bus.Pub(topic, payload)

	select {
	case event := <-events:
		fmt.Printf("Unexpected event: %v", event)
	case <-time.After(100 * time.Millisecond):
		// success
	}
}

func TestInMemory_SubscribeMultiple(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()

	bus := NewInMemory(ctx)

	topic := "test-topic"
	payload := "test-payload"

	eventsOne, err := bus.Sub(ctx, topic)
	if err != nil {
		t.Fatalf("Failed to subscribe to topic: %v", err)
	}

	eventsTwo, err := bus.Sub(ctx, topic)
	if err != nil {
		t.Fatalf("Failed to subscribe to topic: %v", err)
	}

	bus.Pub(topic, payload)

	var (
		oneReceived = false
		twoReceived = false
	)

	for {
		select {
		case e := <-eventsOne:
			if oneReceived {
				continue
			}

			if e.Topic != topic {
				t.Errorf("Expected topic %s, got %s", topic, e.Topic)
			}
			if e.Payload != payload {
				t.Errorf("Expected payload %v, got %v", payload, e.Payload)
			}
			oneReceived = true
			slog.Info("Got event 1")

		case e := <-eventsTwo:
			if twoReceived {
				continue
			}

			if e.Topic != topic {
				t.Errorf("Expected topic %s, got %s", topic, e.Topic)
			}
			if e.Payload != payload {
				t.Errorf("Expected payload %v, got %v", payload, e.Payload)
			}
			twoReceived = true
			slog.Info("Got event 2")
		default:
			if oneReceived || twoReceived {
				return
			}

		case <-time.After(100 * time.Millisecond):
			break
		}
	}

	if !oneReceived || !twoReceived {
		t.Error("Expected one e")
	}
}
