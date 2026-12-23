package config

import (
	"log"
	"studybuddy/internal/models"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedDatabase(db *gorm.DB) {
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	if userCount > 0 {
		log.Println("Baza de date contine deja date. Seedind omis.")
		return
	}

	log.Println("Se populeaza baza de date cu date de test...")

	hashPassword := func(pw string) string {
		b, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		return string(b)
	}

	users := []models.User{
		{Name: "Admin StudyBuddy", Email: "admin@studybuddy.ro", PasswordHash: hashPassword("admin123"), Role: "admin", Bio: "Administratorul platformei.", IsPublic: true},
		{Name: "Maria Popescu", Email: "maria@student.ro", PasswordHash: hashPassword("parola123"), Role: "member", Bio: "Pasionată de Go și backend.", IsPublic: true},
		{Name: "Andrei Ionescu", Email: "andrei@student.ro", PasswordHash: hashPassword("parola123"), Role: "member", Bio: "Învăț PostgreSQL și Docker.", IsPublic: false},
		{Name: "Elena Dumitrescu", Email: "elena@student.ro", PasswordHash: hashPassword("parola123"), Role: "member", Bio: "Frontend & UI/UX.", IsPublic: true},
		{Name: "Radu Marinescu", Email: "radu@student.ro", PasswordHash: hashPassword("parola123"), Role: "member", Bio: "Algoritmi și structuri de date.", IsPublic: true},
	}

	if err := db.Create(&users).Error; err != nil {
		log.Fatal("Eroare la seeding users: ", err)
	}

	now := time.Now()
	sessions := []models.StudySession{
		{
			CreatorID:       users[1].ID,
			Title:           "Recapitulare Gin & Middleware în Go",
			Subject:         "Golang",
			Description:     "Lucrăm împreună la un REST API cu Gin și middleware de autentificare.",
			StartTime:       now.Add(24 * time.Hour),
			EndTime:         now.Add(26 * time.Hour),
			MaxParticipants: 6,
			Level:           "incepator",
			Mode:            "online",
		},
		{
			CreatorID:       users[2].ID,
			Title:           "GORM și relații între tabele în PostgreSQL",
			Subject:         "Baze de Date",
			Description:     "Discutăm migrații SQL, chei străine și interogări optimizate.",
			StartTime:       now.Add(48 * time.Hour),
			EndTime:         now.Add(50 * time.Hour),
			MaxParticipants: 5,
			Level:           "mediu",
			Mode:            "fizic",
		},
		{
			CreatorID:       users[4].ID,
			Title:           "Probleme de Grafuri pentru examen",
			Subject:         "Algoritmi",
			Description:     "Rezolvăm BFS, DFS și Dijkstra pas cu pas.",
			StartTime:       now.Add(72 * time.Hour),
			EndTime:         now.Add(75 * time.Hour),
			MaxParticipants: 10,
			Level:           "avansat",
			Mode:            "online",
		},
		{
			CreatorID:       users[3].ID,
			Title:           "HTML + TailwindCSS pentru proiecte de facultate",
			Subject:         "Frontend",
			Description:     "Construim rapid o interfață curată pentru un REST API.",
			StartTime:       now.Add(96 * time.Hour),
			EndTime:         now.Add(98 * time.Hour),
			MaxParticipants: 8,
			Level:           "incepator",
			Mode:            "online",
		},
	}

	if err := db.Create(&sessions).Error; err != nil {
		log.Fatal("Eroare la seeding study_sessions: ", err)
	}

	db.Create(&models.Follow{FollowerID: users[1].ID, FollowingID: users[2].ID, Status: "pending"})
	db.Create(&models.JoinRequest{SessionID: sessions[0].ID, UserID: users[3].ID, Status: "pending"})

	log.Println("Seeding finalizat cu succes!")
}
