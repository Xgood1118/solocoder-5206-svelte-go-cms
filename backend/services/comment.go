package services

import (
	"cms-backend/models"
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CreateCommentRequest struct {
	Content  string `json:"content"`
	ParentID string `json:"parentId"`
}

func GetComments(c *gin.Context) {
	contentId := c.Param("contentId")

	var comments []*models.Comment
	models.Store.Comments.Range(func(key, value interface{}) bool {
		comment := value.(*models.Comment)
		if comment.ContentID == contentId && !comment.IsPending {
			comments = append(comments, comment)
		}
		return true
	})

	sort.Slice(comments, func(i, j int) bool {
		return comments[i].CreatedAt.After(comments[j].CreatedAt)
	})

	c.JSON(http.StatusOK, comments)
}

func GetPendingComments(c *gin.Context) {
	user := c.MustGet("user").(*models.User)
	if user.Role != models.RoleAdmin && user.Role != models.RoleReviewer {
		c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
		return
	}

	var comments []*models.Comment
	models.Store.Comments.Range(func(key, value interface{}) bool {
		comment := value.(*models.Comment)
		if comment.IsPending {
			comments = append(comments, comment)
		}
		return true
	})

	c.JSON(http.StatusOK, comments)
}

func CreateComment(c *gin.Context) {
	user := c.MustGet("user").(*models.User)
	contentId := c.Param("contentId")

	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isPending := FilterSensitiveWords(req.Content)

	comment := &models.Comment{
		ID:        uuid.New().String(),
		ContentID: contentId,
		UserID:    user.ID,
		Username:  user.Username,
		ParentID:  req.ParentID,
		Content:   req.Content,
		LikeCount: 0,
		LikedBy:   []string{},
		IsPending: isPending,
		CreatedAt: time.Now(),
	}

	models.Store.Comments.Store(comment.ID, comment)
	c.JSON(http.StatusCreated, comment)
}

func ApproveComment(c *gin.Context) {
	user := c.MustGet("user").(*models.User)
	if user.Role != models.RoleAdmin && user.Role != models.RoleReviewer {
		c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
		return
	}

	commentId := c.Param("commentId")
	value, ok := models.Store.Comments.Load(commentId)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Comment not found"})
		return
	}

	comment := value.(*models.Comment)
	comment.IsPending = false
	models.Store.Comments.Store(commentId, comment)

	c.JSON(http.StatusOK, comment)
}

func DeleteComment(c *gin.Context) {
	user := c.MustGet("user").(*models.User)
	commentId := c.Param("commentId")

	value, ok := models.Store.Comments.Load(commentId)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Comment not found"})
		return
	}

	comment := value.(*models.Comment)
	if user.Role != models.RoleAdmin && comment.UserID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Cannot delete this comment"})
		return
	}

	models.Store.Comments.Delete(commentId)
	c.JSON(http.StatusOK, gin.H{"message": "Comment deleted"})
}

func LikeComment(c *gin.Context) {
	user := c.MustGet("user").(*models.User)
	commentId := c.Param("commentId")

	value, ok := models.Store.Comments.Load(commentId)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Comment not found"})
		return
	}

	comment := value.(*models.Comment)

	for _, uid := range comment.LikedBy {
		if uid == user.ID {
			c.JSON(http.StatusOK, comment)
			return
		}
	}

	comment.LikedBy = append(comment.LikedBy, user.ID)
	comment.LikeCount++
	models.Store.Comments.Store(commentId, comment)

	c.JSON(http.StatusOK, comment)
}
