package sample

import (
	"time"

	"github.com/google/uuid"

	"github.com/alan/goabp/internal/abp/domain"
)

type TodoAggregate struct {
	domain.AggregateRootBase[TodoAggregate]
	Title     string
	Completed bool
}

func NewTodoAggregate(title string) *TodoAggregate {
	t := &TodoAggregate{
		Title:     title,
		Completed: false,
	}
	t.EntityBase.Id = uuid.New()
	t.EntityBase.CreationTime = time.Now()
	t.AddDomainEvent(&TodoCreatedEvent{
		DomainEventBase: domain.DomainEventBase{
			EventId:   uuid.New(),
			OccurTime: time.Now(),
		},
		TodoId: t.EntityBase.Id,
		Title:  t.Title,
	})
	return t
}

func (t *TodoAggregate) Complete() {
	if t.Completed {
		return
	}
	t.Completed = true
	t.AddDomainEvent(&TodoCompletedEvent{
		DomainEventBase: domain.DomainEventBase{
			EventId:   uuid.New(),
			OccurTime: time.Now(),
		},
		TodoId: t.EntityBase.Id,
	})
}

func (t *TodoAggregate) Uncomplete() {
	if !t.Completed {
		return
	}
	t.Completed = false
	t.AddDomainEvent(&TodoUncompletedEvent{
		DomainEventBase: domain.DomainEventBase{
			EventId:   uuid.New(),
			OccurTime: time.Now(),
		},
		TodoId: t.EntityBase.Id,
	})
}

func (t *TodoAggregate) UpdateTitle(newTitle string) {
	if t.Title == newTitle {
		return
	}
	t.Title = newTitle
	t.AddDomainEvent(&TodoUpdatedEvent{
		DomainEventBase: domain.DomainEventBase{
			EventId:   uuid.New(),
			OccurTime: time.Now(),
		},
		TodoId: t.EntityBase.Id,
		Title:  t.Title,
	})
}

func (e *TodoCreatedEvent) EventName() string     { return "TodoCreated" }
func (e *TodoCompletedEvent) EventName() string   { return "TodoCompleted" }
func (e *TodoUncompletedEvent) EventName() string { return "TodoUncompleted" }
func (e *TodoUpdatedEvent) EventName() string     { return "TodoUpdated" }
