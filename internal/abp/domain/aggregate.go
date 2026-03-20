package domain

import (
	"github.com/google/uuid"
)

type AggregateRoot interface {
	Entity
	GetDomainEvents() []DomainEvent
	ClearDomainEvents()
}

type AggregateRootBase[T any] struct {
	EntityBase[T]
	domainEvents []DomainEvent
}

func (a *AggregateRootBase[T]) GetDomainEvents() []DomainEvent {
	return a.domainEvents
}

func (a *AggregateRootBase[T]) ClearDomainEvents() {
	a.domainEvents = make([]DomainEvent, 0)
}

func (a *AggregateRootBase[T]) AddDomainEvent(event DomainEvent) {
	a.domainEvents = append(a.domainEvents, event)
}

func (a *AggregateRootBase[T]) AddDomainEventFront(event DomainEvent) {
	a.domainEvents = append([]DomainEvent{event}, a.domainEvents...)
}

func NewAggregateRootId() uuid.UUID {
	return uuid.New()
}
