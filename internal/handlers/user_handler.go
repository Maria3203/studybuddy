package handlers

import (
	"net/http"
	"strconv"

	"studybuddy/internal/services"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

type updateProfileRequest struct {
	Name      string `json:"name" binding:"omitempty,min=2,max=100"`
	Bio       string `json:"bio" binding:"max=500"`
	AvatarURL string `json:"avatar_url" binding:"omitempty,url"`
	IsPublic  *bool  `json:"is_public"`
}

type respondFollowRequest struct {
	Action string `json:"action" binding:"required,oneof=accept reject"`
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	targetID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID utilizator invalid"})
		return
	}

	viewerIDVal, _ := c.Get("user_id")
	roleVal, _ := c.Get("role")
	viewerID, _ := viewerIDVal.(uint)
	viewerRole, _ := roleVal.(string)

	profile, err := h.userService.GetProfile(uint(targetID), viewerID, viewerRole)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": profile})

}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDVal, _ := c.Get("user_id")
	userID, _ := userIDVal.(uint)

	user, err := h.userService.UpdateProfile(userID, req.Name, req.Bio, req.AvatarURL, req.IsPublic)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Profil actualizat cu succes!",
		"data":    user,
	})
}

func (h *UserHandler) FollowUser(c *gin.Context) {
	targetID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID utilizator invalid"})
		return
	}

	followerIDVal, _ := c.Get("user_id")
	followerID, _ := followerIDVal.(uint)

	follow, err := h.userService.SendFollowRequest(followerID, uint(targetID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Cerere de urmărire procesată!",
		"data":    follow,
	})
}

func (h *UserHandler) RespondFollow(c *gin.Context) {
	followID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID cerere invalid"})
		return
	}

	var req respondFollowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	currentUserIDVal, _ := c.Get("user_id")
	currentUserID, _ := currentUserIDVal.(uint)

	follow, err := h.userService.RespondFollowRequest(uint(followID), currentUserID, req.Action)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if follow == nil {
		c.JSON(http.StatusOK, gin.H{"message": "Cererea de urmărire a fost respinsă."})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Cererea de urmărire a fost acceptată!",
		"data":    follow,
	})
}

func (h *UserHandler) ListPendingFollows(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID, _ := userIDVal.(uint)

	follows, err := h.userService.GetPendingRequests(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Eroare la încărcarea cererilor"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": follows})
}
