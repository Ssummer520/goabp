package events

import (
	"context"
	"sync"
	"time"

	"github.com/alan/goabp/internal/abp/domain"
	"github.com/google/uuid"
)

type DomainEventRecord struct {
	Event          domain.DomainEvent
	EventData      any
	EventId        uuid.UUID
	EventType      string
	OccuredOn      time.Time
	PublishingTime time.Time
}

type DomainEventManager struct {
	eventBus  EventBus
	published []DomainEventRecord
	mu        sync.Mutex
}

func NewDomainEventManager(eventBus EventBus) *DomainEventManager {
	return &DomainEventManager{
		eventBus:  eventBus,
		published: make([]DomainEventRecord, 0),
	}
}

func (m *DomainEventManager) AddDomainEvent(entity domain.AggregateRoot) {
	events := entity.GetDomainEvents()
	for _, ev := range events {
		record := DomainEventRecord{
			Event:          ev,
			EventData:      ev,
			EventId:        uuid.New(),
			EventType:      ev.EventName(),
			OccuredOn:      ev.OccuredOn(),
			PublishingTime: time.Now(),
		}
		m.published = append(m.published, record)
	}
}

func (m *DomainEventManager) PublishEvents(ctx context.Context, entity domain.AggregateRoot) error {
	events := entity.GetDomainEvents()
	for _, ev := range events {
		if err := m.eventBus.Publish(ctx, ev); err != nil {
			return err
		}
	}
	entity.ClearDomainEvents()
	return nil
}

func (m *DomainEventManager) PublishAll(ctx context.Context, entities ...domain.AggregateRoot) error {
	for _, entity := range entities {
		if err := m.PublishEvents(ctx, entity); err != nil {
			return err
		}
	}
	return nil
}

func (m *DomainEventManager) GetPublishedEvents() []DomainEventRecord {
	return m.published
}

func (m *DomainEventManager) ClearPublished() {
	m.published = make([]DomainEventRecord, 0)
}
