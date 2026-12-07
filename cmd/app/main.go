package main

import (
	"log/slog"
	"os"

	"github.com/CAATHARSIS/qr-code-api/internal/config"
	"github.com/CAATHARSIS/qr-code-api/internal/database"
	"github.com/CAATHARSIS/qr-code-api/internal/handlers"
	"github.com/CAATHARSIS/qr-code-api/internal/logger"
	"github.com/CAATHARSIS/qr-code-api/internal/repository"
	"github.com/CAATHARSIS/qr-code-api/internal/service"
	"github.com/gin-gonic/gin"

	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()

	log := logger.NewLogger("local")

	log.Info("starting qr-code-api", "env", "local")

	appDB, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Error("Failed to connect to database", "error", err)
		if err := appDB.Close(); err != nil {
			log.Error("Failed to close app db", "error", err)
		}
		os.Exit(1)
	}

	repo := repository.NewRepository(appDB, log)
	service := service.NewQRCodeService(repo)
	handler := handlers.NewQRCodeHandler(service, log)

	r := gin.Default()

	api := r.Group("/api/v1")
	{
		subjects := api.Group("/subjects")
		{
			subjects.POST("", handler.CreateSubject)
			subjects.GET("", handler.ListSubjects)
			subjects.GET("/:id", handler.GetSubjectByID)
			subjects.PUT("/:id", handler.UpdateSubject)
			subjects.DELETE("/:id", handler.DeleteSubjectByID)
		}

		groups := api.Group("/groups")
		{
			groups.POST("", handler.CreateGroup)
			groups.GET("", handler.ListGroups)
			groups.GET("/:id", handler.GetGroupByID)
			groups.PUT("/:id", handler.UpdateGroup)
			groups.DELETE("/:id", handler.DeleteGroupByID)
		}

		classrooms := api.Group("/classrooms")
		{
			classrooms.POST("", handler.CreateClassroom)
			classrooms.GET("", handler.ListClassrooms)
			classrooms.GET("/:id", handler.GetClassroomByID)
			classrooms.PUT("/:id", handler.UpdateClassroom)
			classrooms.DELETE("/:id", handler.DeleteClassroomByID)
		}

		users := api.Group("/users")
		{
			users.POST("", handler.CreateUser)
			users.GET("/:id", handler.GetUserByID)
			users.PUT("/:id", handler.UpdateUser)
			users.DELETE("/:id", handler.DeleteUserByID)
		}

		events := api.Group("/events")
		{
			events.POST("", handler.CreateEvent)
			events.GET("/:id/qr", handler.GetQR)
			events.POST("/:id/qr/rotate", handler.RotateQR)
			events.POST("/:id/attendance", handler.MarkManual)
			events.GET("/:id/attendance", handler.ListAttendance)
		}

		api.POST("/attendance/scan", handler.ScanQR)
	}

	if err := r.Run(":8080"); err != nil {
		log.Error("server failed", slog.String("error", err.Error()))
	}
}
