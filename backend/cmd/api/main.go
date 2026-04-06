package main

import (
	http "exam-app/adapter/http"
	postgresRepo "exam-app/adapter/postgres"
	"exam-app/infrastructure"
	"exam-app/usecase"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

//	@title			Exam App API
//	@version		1.0
//	@description	REST API for managing exam questions — IT 08
//	@description	Architecture: Hexagonal | Framework: Fiber v3 | ORM: GORM | DB: PostgreSQL
//	@host			localhost:8080
//	@BasePath		/api
//	@schemes		http

// questionModel is declared here for AutoMigrate only.
type questionModel struct {
	gorm.Model
	Number  int    `gorm:"not null;index"`
	Text    string `gorm:"not null"`
	Choice1 string `gorm:"not null"`
	Choice2 string `gorm:"not null"`
	Choice3 string `gorm:"not null"`
	Choice4 string `gorm:"not null"`
}

func (questionModel) TableName() string { return "questions" }

func main() {
	db, err := infrastructure.NewDB(infrastructure.Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "postgres"),
		DBName:   getEnv("DB_NAME", "examdb"),
	})
	if err != nil {
		log.Fatalf("❌ database connection failed: %v", err)
	}
	log.Println("✅ connected to PostgreSQL")

	if err := db.AutoMigrate(&questionModel{}); err != nil {
		log.Fatalf("❌ migration failed: %v", err)
	}

	infrastructure.SeedQuestions(db)

	repo := postgresRepo.NewPostgresRepository(db)
	svc := usecase.NewQuestionUsecase(repo)

	app := fiber.New(fiber.Config{
		AppName: "Exam API v1.0",
	})
	http.SetupRouter(app, svc)

	port := getEnv("PORT", "8080")
	log.Printf("🚀 Listening :%s", port)
	log.Printf("📖 Swagger UI  → http://localhost:%s/swagger/", port)
	log.Printf("📄 OpenAPI JSON→ http://localhost:%s/swagger/doc.json", port)
	log.Fatal(app.Listen(":" + port))
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
