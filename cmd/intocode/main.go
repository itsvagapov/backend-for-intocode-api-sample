package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/intocode/intocode-backend-api-sample/internal/config"
	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"github.com/intocode/intocode-backend-api-sample/internal/repository"
	"github.com/intocode/intocode-backend-api-sample/internal/services"
	"github.com/intocode/intocode-backend-api-sample/internal/transport"
)

func main() {
	db := config.SetUpDatabaseConnection()

	if err := db.AutoMigrate(
		&models.Student{},
		&models.Group{},
		&models.Note{},
		&models.Payment{},
	); err != nil {
		log.Fatalf("не удалось выполнить миграции: %v", err)
	}

	groupRepo := repository.NewGroupRepository(db)
	studentRepo := repository.NewStudentRepository(db)
	noteRepo := repository.NewNoteRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)

	groupService := services.NewGroupService(groupRepo, studentRepo)
	studentService := services.NewStudentService(studentRepo, groupRepo)
	noteService := services.NewNoteService(noteRepo, studentRepo)
	paymentService := services.NewPaymentService(paymentRepo, studentRepo)

	router := gin.Default()

	transport.RegisterRoutes(
		router,
		groupService,
		studentService,
		noteService,
		paymentService,
	)

	if err := router.Run(); err != nil {
		log.Fatalf("не удалось запустить HTTP-сервер: %v", err)
	}
}