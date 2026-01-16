package router

import (
	"net/http"

	"WarehouseControl/internal/handler"
	"WarehouseControl/internal/middleware"

	"github.com/wb-go/wbf/ginext"
)

func New(h *handler.Handler, jwtSecret string) *ginext.Engine {
	e := ginext.New("")
	e.Use(ginext.Recovery(), ginext.Logger())

	jwt := middleware.NewJWT(jwtSecret)

	api := e.Group("/api")

	auth := api.Group("/auth")
	{
		auth.POST("/login", h.Login)
	}

	protected := api.Group("")
	protected.Use(jwt.RequireAuth())

	items := protected.Group("/items")
	{
		items.GET("", h.GetAllItems)
		items.GET("/:id", h.GetItem)

		items.POST("", middleware.RequireRole("admin", "manager"), h.CreateItem)
		items.PUT("/:id", middleware.RequireRole("admin", "manager"), h.UpdateItem)
		items.DELETE("/:id", middleware.RequireRole("admin", "manager"), h.DeleteItem)

	}

	history := protected.Group("/history")
	{
		history.GET("/item/:item_id/history", middleware.RequireRole("admin", "manager"), h.GetHistoryByItem)
		history.GET("/item/:item_id/export", middleware.RequireRole("admin", "manager"), h.ExportChangesCSV)
		history.GET("/:id", middleware.RequireRole("admin"), h.GetHistoryByID)
		history.GET("/user/:user_id", middleware.RequireRole("admin"), h.GetHistoryByUser)
	}

	e.NoRoute(func(c *ginext.Context) {
		if c.Request.URL.Path == "/" {
			http.ServeFile(c.Writer, c.Request, "static/index.html")
			return
		}
		c.Status(http.StatusNotFound)
	})

	return e
}
