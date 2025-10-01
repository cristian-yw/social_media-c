package handlers

import (
	repository "final_test/internals/repositories"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type FollowHandler struct {
	Repo *repository.FollowRepository
}

func NewFollowHandler(repo *repository.FollowRepository) *FollowHandler {
	return &FollowHandler{Repo: repo}
}

// POST /follow
func (h *FollowHandler) FollowUser(c *gin.Context) {
	var body struct {
		FollowingID uuid.UUID `json:"following_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ambil user_id dari context middleware
	followerStr := c.GetString("user_id")
	followerID, err := uuid.Parse(followerStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid follower UUID"})
		return
	}

	// panggil repository untuk insert
	if err := h.Repo.CreateFollow(c, followerID, body.FollowingID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully followed"})
}

// DELETE /unfollow
func (h *FollowHandler) UnfollowUser(c *gin.Context) {
	var body struct {
		FollowingID uuid.UUID `json:"following_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	followerStr := c.GetString("user_id")
	followerID, err := uuid.Parse(followerStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid follower UUID"})
		return
	}

	if err := h.Repo.DeleteFollow(c, followerID, body.FollowingID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully unfollowed"})
}
