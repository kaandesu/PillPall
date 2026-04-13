package router

import (
	"github.com/gin-gonic/gin"
	"github.com/pocketbase/pocketbase"

	"fullstack4agents/internal/config"
	"fullstack4agents/internal/handlers"
	"fullstack4agents/internal/middleware"
)

func New(app *pocketbase.PocketBase, cfg *config.Config) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())

	api := r.Group("/api")
	{
		api.GET("/health", handlers.Health)

		// Public: email confirmation click-through (no auth required)
		logHandler := handlers.NewReminderLogHandler(app)
		api.GET("/confirm/:token", logHandler.Confirm)

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.RequireAuth(app))
		{
			// Profile
			protected.GET("/me", handlers.GetMe(app))
			protected.PATCH("/me", handlers.UpdateMe(app))

			// Schedules
			schedH := handlers.NewScheduleHandler(app)
			protected.GET("/schedules", schedH.List)
			protected.POST("/schedules", schedH.Create)
			protected.PUT("/schedules/:id", schedH.Update)
			protected.DELETE("/schedules/:id", schedH.Delete)

			// Reminders
			remH := handlers.NewReminderHandler(app)
			protected.GET("/reminders", remH.List)
			protected.POST("/reminders", remH.Create)
			protected.PUT("/reminders/:id", remH.Update)
			protected.DELETE("/reminders/:id", remH.Delete)

			// Reminder logs
			protected.GET("/reminder-logs", logHandler.List)
			protected.PATCH("/reminder-logs/:id/mark", logHandler.Mark)
		}
	}

	return r
}
