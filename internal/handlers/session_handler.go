package handlers

import (
	"net/http"
	"strconv"
	"studybuddy/internal/services"
	"time"

	"github.com/gin-gonic/gin"
)

type SessionHandler struct {
	sessionService *services.SessionService
}

func NewSessionHandler(sessionService *services.SessionService) *SessionHandler {
	return &SessionHandler{sessionService}
}

type createSessionRequest struct {
	Title           string    `json:"title" binding:"required,min=3,max=150"`
	Subject         string    `json:"subject" binding:"required,min=2,max=100"`
	Description     string    `json:"description" binding:"max=1000"`
	StartTime       time.Time `json:"start_time" binding:"required"`
	EndTime         time.Time `json:"end_time" binding:"required"`
	MaxParticipants int       `json:"max_participants" binding:"required,min=2,max=50"`
	Level           string    `json:"level" binding:"required,max=20"`
	Mode            string    `json:"mode" binding:"required,max=20"`
}

type updateSessionRequest struct {
	Title           string     `json:"title" binding:"omitempty,min=3,max=150"`
	Subject         string     `json:"subject" binding:"omitempty,min=2,max=100"`
	Description     string     `json:"description" binding:"omitempty,max=1000"`
	StartTime       *time.Time `json:"start_time"`
	EndTime         *time.Time `json:"end_time"`
	MaxParticipants *int       `json:"max_participants" binding:"omitempty,min=2,max=50"`
	Level           string     `json:"level" binding:"omitempty,max=20"`
	Mode            string     `json:"mode" binding:"omitempty,max=20"`
}

func (h *SessionHandler) Create(c *gin.Context) {
	var req createSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDVal, _ := c.Get("user_id")
	userID, _ := userIDVal.(uint)

	session, err := h.sessionService.CreateSession(
		userID,
		req.Title,
		req.Subject,
		req.Description,
		req.Level,
		req.Mode,
		req.StartTime,
		req.EndTime,
		req.MaxParticipants,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Sesiune de studiu creata cu succes!",
		"data":    session,
	})
}

func (h *SessionHandler) List(c *gin.Context) {
	subject := c.Query("subject") // filtrare optionala: ?subject=go
	level := c.Query("level")
	mode := c.Query("mode")

	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		page = 1
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil {
		limit = 10
	}

	sessions, total, err := h.sessionService.ListSessions(subject, level, mode, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Eroare la incarcarea sesiunilor"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": sessions,
		"meta": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *SessionHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID sesiune invalid"})
		return
	}

	session, err := h.sessionService.GetSessionByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": session})
}

func (h *SessionHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID sesiune invalid"})
		return
	}

	var req updateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDVal, _ := c.Get("user_id")
	roleVal, _ := c.Get("role")
	userID, _ := userIDVal.(uint)
	role, _ := roleVal.(string)

	session, err := h.sessionService.UpdateSession(
		uint(id),
		userID,
		role,
		req.Title,
		req.Subject,
		req.Description,
		req.Level,
		req.Mode,
		req.StartTime,
		req.EndTime,
		req.MaxParticipants,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Sesiune actualizata cu succes!",
		"data":    session,
	})
}

func (h *SessionHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID sesiune invalid"})
		return
	}

	userIDVal, _ := c.Get("user_id")
	roleVal, _ := c.Get("role")
	userID, _ := userIDVal.(uint)
	role, _ := roleVal.(string)

	if err := h.sessionService.DeleteSession(uint(id), userID, role); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sesiune stearsa cu succes!"})
}
