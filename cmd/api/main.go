package main

import (
	"log"
	"net/http"
	"os"

	"studybuddy/internal/config"

	"studybuddy/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Atenție: fișierul .env nu a fost găsit, se folosesc variabilele de mediu.")
	}

	db := config.ConnectDB()

	// Creează/actualizează tabelele pe baza modelelor (complementar cu fișierele din /migrations)
	if err := db.AutoMigrate(
		&models.User{},
		&models.Follow{},
		&models.StudySession{},
		&models.JoinRequest{},
	); err != nil {
		log.Fatal("Eroare la AutoMigrate: ", err)
	}

	config.SeedDatabase(db)

	r := gin.Default()

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "StudyBuddy API rulează!",
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server pornit pe http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Eroare la pornirea serverului: ", err)
	}
}
