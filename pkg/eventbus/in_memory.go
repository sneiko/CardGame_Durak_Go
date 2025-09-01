package eventbus

import (
	"context"
	"log/slog"
	"sync"
)

type InMemory struct {
	logger        *slog.Logger
	queue         *Queue[Event]
	subscriptions map[string][]chan Event
	mu            sync.RWMutex
	wg            sync.WaitGroup
}

func NewInMemory(ctx context.Context) *InMemory {
	logger := slog.With("module", "InMemEventBus")

	eb := &InMemory{
		logger:        logger,
		queue:         NewQueue[Event](),
		subscriptions: make(map[string][]chan Event),
	}

	eb.wg.Add(1)
	go func() {
		defer eb.wg.Done()
		eb.eventLoop(ctx)
	}()

	return eb
}

func (e *InMemory) eventLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			event, ok := e.queue.Pop()
			if !ok {
				continue
			}

			e.mu.RLock()
			chs, exists := e.subscriptions[event.Topic]
			e.mu.RUnlock()

			if !exists {
				continue
			}

			for _, ch := range chs {
				select {
				case ch <- event:
				case <-ctx.Done():
					return
				default:
					e.logger.Warn("subscriber channel full or closed, skipping", "topic", event.Topic)
				}
			}
		}
	}
}

func (e *InMemory) Pub(topic string, payload any) {
	e.mu.RLock()
	_, exists := e.subscriptions[topic]
	e.mu.RUnlock()

	if !exists {
		e.logger.Warn("no subscribers for topic", "topic", topic)
		return
	}

	event := NewEvent(topic, payload)
	e.queue.Push(event)
}

func (e *InMemory) Sub(ctx context.Context, topic string) (<-chan Event, error) {
	ch := make(chan Event, 10)

	e.mu.Lock()
	e.subscriptions[topic] = append(e.subscriptions[topic], ch)
	e.mu.Unlock()

	go func() {
		<-ctx.Done()
		e.mu.Lock()
		defer e.mu.Unlock()

		subs := e.subscriptions[topic]
		for i, c := range subs {
			if c == ch {
				e.subscriptions[topic] = append(subs[:i], subs[i+1:]...)
				break
			}
		}

		close(ch)
	}()

	return ch, nil
}

func (e *InMemory) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, chs := range e.subscriptions {
		for _, ch := range chs {
			close(ch)
		}
	}

	e.subscriptions = make(map[string][]chan Event)
}
