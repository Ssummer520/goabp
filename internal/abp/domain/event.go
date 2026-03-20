package domain

import (
	"time"

	"github.com/google/uuid"
)

type DomainEvent interface {
	EventName() string
	OccuredOn() time.Time
}

type DomainEventBase struct {
	EventId   uuid.UUID `json:"eventId"`
	OccurTime time.Time `json:"occurTime"`
}

func (e *DomainEventBase) OccuredOn() time.Time {
	return e.OccurTime
}

type DomainEvents struct {
	events []DomainEvent
}

func NewDomainEvents() *DomainEvents {
	return &DomainEvents{}
}

func (de *DomainEvents) Add(event DomainEvent) {
	de.events = append(de.events, event)
}

func (de *DomainEvents) GetAll() []DomainEvent {
	return de.events
}

func (de *DomainEvents) Clear() {
	de.events = make([]DomainEvent, 0)
}

func (de *DomainEvents) Count() int {
	return len(de.events)
}
