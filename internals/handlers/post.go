package handlers

import (
	"final_test/internals/models"
	repository "final_test/internals/repositories"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PostHandler struct {
	PostRepo *repository.PostRepository
}

func NewPostHandler(repo *repository.PostRepository) *PostHandler {
	return &PostHandler{PostRepo: repo}
}

func (h *PostHandler) CreatePost(c *gin.Context) {
	userID := c.GetString("user_id") // dari JWT middleware

	content := c.PostForm("content")

	// ambil file
	file, err := c.FormFile("image")
	var imageURL string
	if err == nil {
		// simpan file ke folder public/uploads
		path := "public/uploads/" + file.Filename
		if err := c.SaveUploadedFile(file, path); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save image"})
			return
		}
		imageURL = "/uploads/" + file.Filename
	}

	post := &models.Post{
		UserID:   userID,
		Content:  content,
		ImageURL: &imageURL,
	}

	if err := h.PostRepo.Create(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Post created successfully",
		"post":    post,
	})
}

// GET /feed
func (h *PostHandler) GetFeed(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	posts, err := h.PostRepo.GetPostsFromFollowings(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, posts)
}
