package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ApiGroup struct {
	engine *gin.Engine
	group  *gin.RouterGroup
	prefix string
}

type ApiRouter struct {
	engine *gin.Engine
}

func NewApiRouter(engine *gin.Engine) *ApiRouter {
	return &ApiRouter{engine: engine}
}

func (r *ApiRouter) GetEngine() *gin.Engine {
	return r.engine
}

func (r *ApiRouter) Group(prefix string, middlewares ...gin.HandlerFunc) *ApiGroup {
	return &ApiGroup{
		engine: r.engine,
		group:  r.engine.Group(prefix, middlewares...),
		prefix: prefix,
	}
}

func (g *ApiGroup) Use(middlewares ...gin.HandlerFunc) *ApiGroup {
	g.group.Use(middlewares...)
	return g
}

func (g *ApiGroup) GET(relativePath string, handlers ...gin.HandlerFunc) {
	g.group.GET(relativePath, handlers...)
}

func (g *ApiGroup) POST(relativePath string, handlers ...gin.HandlerFunc) {
	g.group.POST(relativePath, handlers...)
}

func (g *ApiGroup) PUT(relativePath string, handlers ...gin.HandlerFunc) {
	g.group.PUT(relativePath, handlers...)
}

func (g *ApiGroup) PATCH(relativePath string, handlers ...gin.HandlerFunc) {
	g.group.PATCH(relativePath, handlers...)
}

func (g *ApiGroup) DELETE(relativePath string, handlers ...gin.HandlerFunc) {
	g.group.DELETE(relativePath, handlers...)
}

func (g *ApiGroup) OPTIONS(relativePath string, handlers ...gin.HandlerFunc) {
	g.group.OPTIONS(relativePath, handlers...)
}

func (g *ApiGroup) HEAD(relativePath string, handlers ...gin.HandlerFunc) {
	g.group.HEAD(relativePath, handlers...)
}

func (g *ApiGroup) Any(relativePath string, handlers ...gin.HandlerFunc) {
	g.group.Any(relativePath, handlers...)
}

func (g *ApiGroup) RouterGroup() *gin.RouterGroup {
	return g.group
}

func (g *ApiGroup) RegisterRoutes(fn func(g *ApiGroup)) {
	fn(g)
}

func HealthCheck(engine *gin.Engine) {
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "goabp",
		})
	})
}
