package events

import (
	"context"
	"reflect"
	"sync"
)

type EventBus interface {
	Publish(ctx context.Context, event any) error
	Subscribe(eventType reflect.Type, handler any) error
	SubscribeFunc(eventType reflect.Type, handler func(ctx context.Context, event any) error) error
	Unsubscribe(eventType reflect.Type, handler any) error
}

type LocalEventBus struct {
	handlers map[string][]*eventHandler
	mu       sync.RWMutex
}

type eventHandler struct {
	reflect.Value
	fn reflect.Value
}

func NewLocalEventBus() *LocalEventBus {
	return &LocalEventBus{
		handlers: make(map[string][]*eventHandler),
	}
}

func (b *LocalEventBus) Publish(ctx context.Context, event any) error {
	if event == nil {
		return nil
	}
	eventType := reflect.TypeOf(event)
	key := eventType.String()

	b.mu.RLock()
	handlers := make([]*eventHandler, len(b.handlers[key]))
	copy(handlers, b.handlers[key])
	b.mu.RUnlock()

	for _, h := range handlers {
		args := []reflect.Value{reflect.ValueOf(ctx), reflect.ValueOf(event)}
		if len(h.fn.Type().In(0)) == 1 && h.fn.Type().In(0) != reflect.TypeOf(ctx) {
			args = args[1:]
		}
		ret := h.fn.Call(args)
		if len(ret) > 0 && !ret[0].IsNil() {
			return ret[0].Interface().(error)
		}
	}
	return nil
}

func (b *LocalEventBus) Subscribe(eventType reflect.Type, handler any) error {
	v := reflect.ValueOf(handler)
	if v.Kind() != reflect.Func {
		return &SubscribeError{EventType: eventType.Name(), Message: "handler must be a function"}
	}
	key := eventType.String()
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[key] = append(b.handlers[key], &eventHandler{Value: v, fn: v})
	return nil
}

func (b *LocalEventBus) SubscribeFunc(eventType reflect.Type, handler func(ctx context.Context, event any) error) error {
	return b.Subscribe(eventType, handler)
}

func (b *LocalEventBus) Unsubscribe(eventType reflect.Type, handler any) error {
	return nil
}

type SubscribeError struct {
	EventType string
	Message   string
}

func (e *SubscribeError) Error() string {
	return e.Message
}
