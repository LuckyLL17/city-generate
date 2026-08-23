package api

import (
	"github.com/gin-gonic/gin"

	"city-generator/internal/handler"
	"city-generator/internal/middleware"
	"city-generator/internal/service"
)

// Router 路由装配器，集中注册所有 API 与静态前端
type Router struct {
	auth *service.AuthService
	city *handler.CityHandler
	exp  *handler.ExportHandler
	auh  *handler.AuthHandler
}

func NewRouter(auth *service.AuthService, auh *handler.AuthHandler, city *handler.CityHandler, exp *handler.ExportHandler) *Router {
	return &Router{auth: auth, auh: auh, city: city, exp: exp}
}

// Setup 构建并返回 gin 引擎；webDir 指向前端静态资源目录
func (r *Router) Setup(mode, webDir string) *gin.Engine {
	gin.SetMode(mode)
	e := gin.New()
	e.Use(gin.Recovery())
	e.Use(middleware.CORS())

	v1 := e.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", r.auh.Register)
		auth.POST("/login", r.auh.Login)
		auth.GET("/me", middleware.Auth(r.auth), r.auh.Profile)

		cities := v1.Group("/cities")
		cities.Use(middleware.Auth(r.auth))
		{
			cities.POST("/generate", r.city.Generate)
			cities.GET("", r.city.List)
			cities.GET("/random", r.city.Random)
			cities.GET("/compare", r.city.Compare)
			cities.GET("/:id", r.city.Get)
			cities.PUT("/:id", r.city.Update)
			cities.DELETE("/:id", r.city.Delete)
			cities.POST("/:id/regenerate", r.city.Regenerate)
			cities.PUT("/:id/lock", r.city.SetLock)
			cities.POST("/:id/modules", r.city.AddModule)
			cities.PUT("/:id/modules/:mid", r.city.UpdateModule)
			cities.DELETE("/:id/modules/:mid", r.city.DeleteModule)
			cities.POST("/:id/notes", r.city.AddNote)
			cities.PUT("/:id/tags", r.city.SetTags)
			cities.GET("/:id/export/markdown", r.exp.Markdown)
			cities.GET("/:id/export/json", r.exp.JSON)
			cities.GET("/:id/export/pdf", r.exp.PDF)
			cities.GET("/:id/export/thumbnail", r.exp.Thumbnail)
			cities.GET("/:id/export/copy", r.exp.Copy)
		}
	}

	e.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	if webDir != "" {
		e.Static("/static", webDir+"/static")
		e.StaticFile("/", webDir+"/index.html")
		e.NoRoute(func(c *gin.Context) { c.File(webDir + "/index.html") })
	}
	return e
}
