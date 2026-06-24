package router

import (
	"net/http"

	"go-gin-clean-arch/internal/handler"
	"go-gin-clean-arch/internal/middleware"
	"go-gin-clean-arch/internal/service"

	"github.com/gin-gonic/gin"
)

func Setup(authService service.AuthService, noteService service.NoteService) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	authHandler := handler.NewAuthHandler(authService)
	noteHandler := handler.NewNoteHandler(noteService)

	// Public routes
	r.POST("/api/register", authHandler.Register)
	r.POST("/api/login", authHandler.Login)

	// Authenticated routes
	auth := r.Group("/api")
	auth.Use(middleware.Authenticate())
	{
		auth.GET("/notes", noteHandler.GetAllNotes)
		auth.GET("/notes/my", noteHandler.GetMyNotes)
		auth.GET("/notes/:id", noteHandler.GetNote)
		auth.POST("/notes", noteHandler.CreateNote)
		auth.PUT("/notes/:id", noteHandler.UpdateNote)
		auth.DELETE("/notes/:id", noteHandler.DeleteNote)
	}

	// Admin routes
	admin := r.Group("/api")
	admin.Use(middleware.Authenticate())
	admin.Use(middleware.RequireRole("admin"))
	{
		admin.GET("/users", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "admin endpoint"})
		})
	}

	return r
}