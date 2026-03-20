package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type SwaggerConfig struct {
	Enabled bool
	URL     string
	Title   string
	Version string
}

func InitSwagger(engine *gin.Engine, cfg SwaggerConfig) {
	if !cfg.Enabled {
		return
	}
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
		ginSwagger.URL(cfg.URL),
		ginSwagger.Title(cfg.Title),
		ginSwagger.Version(cfg.Version),
	))
}

func SwaggerHandler(url string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"url":    url + "/swagger/index.html",
			"status": "swagger enabled",
		})
	}
}
