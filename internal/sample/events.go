package sample

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/alan/goabp/internal/abp/domain"
)

type TodoCreatedEvent struct {
	domain.DomainEventBase
	TodoId uuid.UUID
	Title  string
}

type TodoCompletedEvent struct {
	domain.DomainEventBase
	TodoId uuid.UUID
}

type TodoUncompletedEvent struct {
	domain.DomainEventBase
	TodoId uuid.UUID
}

type TodoUpdatedEvent struct {
	domain.DomainEventBase
	TodoId uuid.UUID
	Title  string
}

type TodoDeletedEvent struct {
	domain.DomainEventBase
	TodoId uuid.UUID
}

type TodoEventHandler struct{}

func NewTodoEventHandler() *TodoEventHandler {
	return &TodoEventHandler{}
}

func (h *TodoEventHandler) HandleTodoCreated(ctx context.Context, event *TodoCreatedEvent) error {
	return nil
}

func (h *TodoEventHandler) HandleTodoCompleted(ctx context.Context, event *TodoCompletedEvent) error {
	return nil
}
