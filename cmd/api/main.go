package main

import (
	"log"
	"net/http"
	"os"

	"studybuddy/internal/config"

	"studybuddy/internal/models"

	"studybuddy/internal/handlers"
	"studybuddy/internal/middleware"
	"studybuddy/internal/repositories"
	"studybuddy/internal/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Încarcă variabilele din .env
	if err := godotenv.Load(); err != nil {
		log.Println("Atenție: fișierul .env nu a fost găsit, se folosesc variabilele de mediu.")
	}

	// 2. Conectează-te la baza de date
	db := config.ConnectDB()

	// 3. Creează/actualizează tabelele pe baza modelelor
	if err := db.AutoMigrate(
		&models.User{},
		&models.Follow{},
		&models.StudySession{},
		&models.JoinRequest{},
	); err != nil {
		log.Fatal("Eroare la AutoMigrate: ", err)
	}

	// 4. Populează baza de date dacă e goală
	config.SeedDatabase(db)

	// 5. Inițializează router-ul Gin
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "StudyBuddy API rulează!",
		})
	})

	// 6. Inițializare straturi (Repository -> Service -> Handler)
	userRepo := repositories.NewUserRepository(db)
	authService := services.NewAuthService(userRepo)
	authHandler := handlers.NewAuthHandler(authService)
	followRepo := repositories.NewFollowRepository(db)
	userService := services.NewUserService(userRepo, followRepo)
	userHandler := handlers.NewUserHandler(userService)
	sessionRepo := repositories.NewSessionRepository(db)
	sessionService := services.NewSessionService(sessionRepo)
	sessionHandler := handlers.NewSessionHandler(sessionService)
	joinRepo := repositories.NewJoinRequestRepository(db)
	joinService := services.NewJoinRequestService(joinRepo, sessionRepo)
	joinHandler := handlers.NewJoinRequestHandler(joinService)

	// 7. Grup API
	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/me", func(c *gin.Context) {
				userID, _ := c.Get("user_id")
				role, _ := c.Get("role")
				c.JSON(http.StatusOK, gin.H{
					"user_id": userID,
					"role":    role,
				})
			})

			protected.GET("/admin/test", middleware.RequiredRole("admin"), func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "Salut, Admin! Ai acces complet. "})
			})

			// Profiluri
			protected.GET("/users/:id", userHandler.GetProfile)
			protected.PUT("/users/me", userHandler.UpdateProfile)

			// Follow
			protected.POST("/users/:id/follow", userHandler.FollowUser)
			protected.GET("/follows/pending", userHandler.ListPendingFollows)
			protected.PUT("/follows/:id", userHandler.RespondFollow)

			// Study Sessions CRUD
			protected.POST("/sessions", sessionHandler.Create)
			protected.GET("/sessions", sessionHandler.List)
			protected.GET("/sessions/:id", sessionHandler.GetByID)
			protected.PUT("/sessions/:id", sessionHandler.Update)
			protected.DELETE("/sessions/:id", sessionHandler.Delete)

			// Join Requests
			protected.POST("/sessions/:id/join", joinHandler.RequestJoin)
			protected.GET("/sessions/:id/requests", joinHandler.ListForSession)
			protected.GET("/requests/me", joinHandler.ListMine)
			protected.PUT("/requests/:id", joinHandler.Respond)

		}
	}

	// 8. Pornește serverul
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server pornit pe http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Eroare la pornirea serverului: ", err)
	}
}
