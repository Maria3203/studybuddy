# StudyBuddy API

Backend REST API pentru o platformă de grupuri de studiu și schimb de cunoștințe, construit în Go.

## Tech Stack
- **Limbaj:** Go (Golang)
- **Framework HTTP:** Gin
- **ORM & DB:** GORM + PostgreSQL (Docker)
- **Autentificare & Securitate:** JWT, bcrypt, RBAC middleware
- **Arhitectură:** Layered (`Handlers` -> `Services` -> `Repositories` + `Middleware`)

## Cum rulezi local

1. Pornește PostgreSQL în Docker:
   ```bash
   docker-compose up -d

2. Creează fișierul .env pornind de la șablon:
    cp .env.example .env

3. Pornește serverul:
    go run ./cmd/api

4. Rulează testele:
    go test -v ./...

## Endpoint-uri principale

> Pentru rutele protejate, adaugă header-ul: `Authorization: Bearer <TOKEN_JWT>`

### Auth
- `POST /api/auth/register` — Înregistrare utilizator
- `POST /api/auth/login` — Autentificare (returnează JWT)

### Users & Follows
- `GET /api/users/me` — Profilul propriu
- `PUT /api/users/me` — Actualizare profil
- `POST /api/users/:id/follow` — Trimite cerere de follow
- `GET /api/follows/pending` — Cereri de follow primite (`pending`)
- `PUT /api/follows/:id` — Acceptă/respinge cerere de follow

### Study Sessions
- `POST /api/sessions` — Creează sesiune de studiu
- `GET /api/sessions` — Listează sesiuni (suportă `?subject=`, `?level=`, `?mode=`, `?page=`, `?limit=`)
- `GET /api/sessions/:id` — Detalii sesiune
- `PUT /api/sessions/:id` — Modifică sesiune (creator / admin)
- `DELETE /api/sessions/:id` — Șterge sesiune (creator / admin)

### Join Requests
- `POST /api/sessions/:id/join` — Trimite cerere de participare
- `GET /api/sessions/:id/requests` — Vezi cererile pentru sesiune (creator / admin)
- `GET /api/requests/me` — Vezi cererile trimise de tine
- `PUT /api/requests/:id` — Răspunde la cerere (`{"action":"accept"}` sau `{"action":"reject"}`)

## Structura proiectului

```text
studybuddy/
├── cmd/api/            # Punctul de intrare în aplicație (main.go, rute)
├── internal/
│   ├── config/         # Configurare și conectare la baza de date
│   ├── handlers/       # Handlere HTTP (Gin)
│   ├── middleware/     # Autentificare JWT și RBAC
│   ├── models/         # Modele GORM (User, Follow, StudySession, JoinRequest)
│   ├── repositories/   # Acces la baza de date
│   └── services/       # Logica de business și teste unitare
├── .env.example
└── README.md
```

