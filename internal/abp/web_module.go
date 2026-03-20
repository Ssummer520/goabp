package abp

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/dig"
	"go.uber.org/zap"

	"github.com/alan/goabp/internal/abp/web"
)

type WebModule struct {
	engine   *gin.Engine
	logger   *zap.Logger
	cfg      WebModuleConfig
	apiGroup *gin.RouterGroup
}

type WebModuleConfig struct {
	Port          int
	Mode          string
	EnableAudit   bool
	EnableTenant  bool
	EnableAuth    bool
	EnableSwagger bool
}

func NewWebModule() *WebModule {
	return &WebModule{
		engine: gin.New(),
		cfg: WebModuleConfig{
			Port:          5000,
			Mode:          "debug",
			EnableAudit:   true,
			EnableTenant:  true,
			EnableAuth:    false,
			EnableSwagger: false,
		},
	}
}

func (m *WebModule) Name() ModuleName {
	return "Abp.Web"
}

func (m *WebModule) Dependencies() []ModuleName {
	return nil
}

func (m *WebModule) PreConfigure(ctx context.Context, app *Application) error {
	gin.SetMode(m.cfg.Mode)
	m.engine.Use(gin.Recovery())
	return nil
}

func (m *WebModule) Configure(ctx context.Context, c *dig.Container) error {
	_ = c.Provide(func() *gin.Engine {
		return m.engine
	})

	_ = c.Provide(func(logger *zap.Logger) *web.AuditMiddleware {
		return web.NewAuditMiddleware(logger)
	})

	_ = c.Provide(func() *web.TenantMiddleware {
		return web.NewTenantMiddleware(nil)
	})

	_ = c.Provide(NewWebHost)

	// 提供 /api 路由组注册表
	registry := web.NewRouterGroupRegistry()
	_ = c.Provide(func() *web.RouterGroupRegistry {
		return registry
	})

	return nil
}

func (m *WebModule) PostConfigure(ctx context.Context, app *Application) error {
	app.Resolve(func(
		engine *gin.Engine,
		registry *web.RouterGroupRegistry,
		auditMw *web.AuditMiddleware,
		tenantMw *web.TenantMiddleware,
	) {
		engine.Use(auditMw.Handler())
		engine.Use(tenantMw.Handler())

		web.HealthCheck(engine)

		// 注册 /api 路由组供其它模块使用
		apiGroup := engine.Group("/api")
		registry.Register("api", apiGroup)
		registry.Register("default", apiGroup)

		m.logger = app.logger
	})

	return nil
}

func (m *WebModule) GetApiGroup() *gin.RouterGroup {
	return m.apiGroup
}

func (m *WebModule) ConfigureEngine(fn func(*gin.Engine)) {
	fn(m.engine)
}

func (m *WebModule) AddMiddleware(mw gin.HandlerFunc) {
	m.engine.Use(mw)
}

func (m *WebModule) AddGroup(prefix string, middlewares ...gin.HandlerFunc) *web.ApiGroup {
	return web.NewApiRouter(m.engine).Group(prefix, middlewares...)
}

func (m *WebModule) RegisterErrorHandlers(exh *ExceptionHandler) {
	m.engine.Use(exh.Handle)
}

func (m *WebModule) GlobalErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    "INTERNAL",
				"message": c.Errors.String(),
			})
		}
	}
}

// WebHost 包装 Gin Engine，用于启动 HTTP 服务
type WebHost struct {
	Engine *gin.Engine
	Logger *zap.Logger
}

func NewWebHost(engine *gin.Engine, logger *zap.Logger) *WebHost {
	return &WebHost{
		Engine: engine,
		Logger: logger,
	}
}
