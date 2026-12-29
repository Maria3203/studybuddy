package handlers

import (
	"net/http"
	"strconv"
	"studybuddy/internal/services"

	"github.com/gin-gonic/gin"
)

type JoinRequestHandler struct {
	joinService *services.JoinRequestService
}

func NewJoinRequestHandler(joinService *services.JoinRequestService) *JoinRequestHandler {
	return &JoinRequestHandler{joinService: joinService}
}

type respondJoinRequest struct {
	Action string `json:"action" binding:"required,oneof=accept reject"`
}

func (h *JoinRequestHandler) RequestJoin(c *gin.Context) {
	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID sesiune invalid"})
		return
	}

	userIDVal, _ := c.Get("user_id")
	userID, _ := userIDVal.(uint)

	req, err := h.joinService.RequestToJoin(uint(sessionID), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Cerere de participare trimisa!",
		"data":    req,
	})
}

func (h *JoinRequestHandler) ListForSession(c *gin.Context) {
	sessionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID sesiune invalid"})
		return
	}

	userIDVal, _ := c.Get("user_id")
	roleVal, _ := c.Get("role")
	userID, _ := userIDVal.(uint)
	role, _ := roleVal.(string)

	requests, err := h.joinService.ListForSession(uint(sessionID), userID, role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": requests})
}

func (h *JoinRequestHandler) ListMine(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID, _ := userIDVal.(uint)

	requests, err := h.joinService.ListMyRequests(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Eroare la incarcarea cererilor"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": requests})
}

func (h *JoinRequestHandler) Respond(c *gin.Context) {
	requestID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID cerere invalid"})
		return
	}

	var body respondJoinRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDVal, _ := c.Get("user_id")
	roleVal, _ := c.Get("role")
	userID, _ := userIDVal.(uint)
	role, _ := roleVal.(string)

	req, err := h.joinService.RespondToRequest(uint(requestID), userID, role, body.Action)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Raspuns inregistrat cu succes!",
		"data":    req,
	})
}
