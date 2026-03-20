package abp

import (
	"context"
	"fmt"

	"go.uber.org/dig"
	"go.uber.org/zap"
)

// ModuleName 模块唯一名称
type ModuleName string

// Module 定义一个类似 ABP Module 的基础接口
type Module interface {
	// Name 返回模块名称
	Name() ModuleName
	// Dependencies 返回当前模块依赖的其它模块名称
	Dependencies() []ModuleName
	// PreConfigure 在依赖注入之前调用，用于注册全局选项
	PreConfigure(ctx context.Context, app *Application) error
	// Configure 注册依赖和服务
	Configure(ctx context.Context, c *dig.Container) error
	// PostConfigure 在所有模块 Configure 完成后调用
	PostConfigure(ctx context.Context, app *Application) error
}

// Application 是 Go 版 ABP 的宿主
type Application struct {
	container *dig.Container
	logger    *zap.Logger
	modules   []Module
}

// NewApplication 创建 Application，并注入基础设施组件
func NewApplication(logger *zap.Logger, modules ...Module) *Application {
	c := dig.New()

	// 基础依赖
	_ = c.Provide(func() *zap.Logger {
		return logger
	})

	return &Application{
		container: c,
		logger:    logger,
		modules:   modules,
	}
}

// Init 初始化所有模块
func (a *Application) Init(ctx context.Context) error {
	// 简单依赖检查：所有声明的依赖必须存在
	moduleIndex := make(map[ModuleName]Module, len(a.modules))
	for _, m := range a.modules {
		name := m.Name()
		if _, exists := moduleIndex[name]; exists {
			return fmt.Errorf("duplicate module name: %s", name)
		}
		moduleIndex[name] = m
	}

	for _, m := range a.modules {
		for _, dep := range m.Dependencies() {
			if _, ok := moduleIndex[dep]; !ok {
				return fmt.Errorf("module %s depends on %s which is not registered", m.Name(), dep)
			}
		}
	}

	for _, m := range a.modules {
		if err := m.PreConfigure(ctx, a); err != nil {
			return err
		}
	}

	for _, m := range a.modules {
		if err := m.Configure(ctx, a.container); err != nil {
			return err
		}
	}

	for _, m := range a.modules {
		if err := m.PostConfigure(ctx, a); err != nil {
			return err
		}
	}

	return nil
}

// Resolve 从容器中解析依赖
func (a *Application) Resolve(fn interface{}) error {
	return a.container.Invoke(fn)
}
