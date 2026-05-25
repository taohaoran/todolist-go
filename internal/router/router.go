package router

import (
	"time"

	"todolist-go/internal/handler"
	"todolist-go/internal/middleware"
	"todolist-go/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Setup(authService *service.AuthService) *gin.Engine {
	r := gin.Default()

	// CORS — allow the Vue dev server on :5173
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:8080"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.Use(middleware.Logger())

	// ---- services ----
	todoService := service.NewTodoService()
	categoryService := service.NewCategoryService()

	// ---- handlers ----
	authH := handler.NewAuthHandler(authService)
	todoH := handler.NewTodoHandler(todoService)
	categoryH := handler.NewCategoryHandler(categoryService)

	// ---- public routes ----
	api := r.Group("/api/v1")
	{
		api.POST("/register", authH.Register)
		api.POST("/login", authH.Login)
	}

	// ---- protected routes ----
	protected := api.Group("")
	protected.Use(middleware.AuthRequired(authService))
	{
		// todos
		protected.POST("/todos", todoH.Create)
		protected.GET("/todos", todoH.List)
		protected.GET("/todos/:id", todoH.GetByID)
		protected.PUT("/todos/:id", todoH.Update)
		protected.DELETE("/todos/:id", todoH.Delete)

		// categories
		protected.POST("/categories", categoryH.Create)
		protected.GET("/categories", categoryH.List)
		protected.PUT("/categories/:id", categoryH.Update)
		protected.DELETE("/categories/:id", categoryH.Delete)
	}

	return r
}
