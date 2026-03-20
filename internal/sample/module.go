package sample

import (
	"context"

	"github.com/alan/goabp/internal/abp"
	"github.com/alan/goabp/internal/abp/events"
	"github.com/alan/goabp/internal/abp/web"
	"go.uber.org/dig"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Module provides a complete Todo domain + application layer module
type Module struct{}

func NewModule() *Module {
	return &Module{}
}

func (m *Module) Name() abp.ModuleName {
	return "Sample.Todo"
}

func (m *Module) Dependencies() []abp.ModuleName {
	return nil
}

func (m *Module) PreConfigure(ctx context.Context, app *abp.Application) error {
	return nil
}

func (m *Module) Configure(ctx context.Context, c *dig.Container) error {
	if err := c.Provide(func() (*gorm.DB, error) {
		db, err := gorm.Open(sqlite.Open("data.db"), &gorm.Config{})
		if err != nil {
			return nil, err
		}
		if err := db.AutoMigrate(&Todo{}); err != nil {
			return nil, err
		}
		return db, nil
	}); err != nil {
		return err
	}

	if err := c.Provide(NewGormTodoRepository); err != nil {
		return err
	}

	if err := c.Provide(NewTodoAppService); err != nil {
		return err
	}

	if err := c.Provide(NewTodoController); err != nil {
		return err
	}

	if err := c.Provide(func() *events.LocalEventBus {
		bus := events.NewLocalEventBus()
		bus.SubscribeFunc(
			(*TodoCreatedEvent)(nil),
			func(ctx context.Context, ev any) error {
				if e, ok := ev.(*TodoCreatedEvent); ok {
					_ = NewTodoEventHandler().HandleTodoCreated(ctx, e)
				}
				return nil
			},
		)
		return bus
	}); err != nil {
		return err
	}

	return nil
}

func (m *Module) PostConfigure(ctx context.Context, app *abp.Application) error {
	app.Resolve(func(
		registry *web.RouterGroupRegistry,
		ctrl *TodoController,
	) {
		apiGroup := registry.Get("api")
		if apiGroup == nil {
			return
		}
		ctrl.RegisterRoutes(apiGroup)
	})
	return nil
}
