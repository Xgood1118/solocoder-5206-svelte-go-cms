package services

import (
	"cms-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := c.GetHeader("X-User-ID")
		username := c.GetHeader("X-Username")
		role := c.GetHeader("X-User-Role")

		if userId == "" {
			userId = "user-" + uuid.New().String()[:8]
			username = "guest"
			role = string(models.RoleEditor)
		}

		user := &models.User{
			ID:       userId,
			Username: username,
			Role:     models.UserRole(role),
		}

		c.Set("user", user)
		c.Next()
	}
}

func RequireRole(requiredRoles ...models.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(*models.User)

		for _, role := range requiredRoles {
			if user.Role == role {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
		c.Abort()
	}
}

func CanEditContent() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(*models.User)

		if user.Role == models.RoleAdmin || user.Role == models.RoleReviewer {
			c.Next()
			return
		}

		contentId := c.Param("id")
		if contentId == "" {
			contentId = c.Param("contentId")
		}

		if contentId == "" {
			c.Next()
			return
		}

		value, ok := models.Store.Contents.Load(contentId)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "Content not found"})
			c.Abort()
			return
		}
		content := value.(*models.Content)

		if content.AuthorID == user.ID {
			c.Next()
			return
		}

		permKey := user.ID + ":" + contentId
		permValue, ok := models.Store.Permissions.Load(permKey)
		if ok {
			perm := permValue.(*models.Permission)
			if perm.CanEdit {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "Cannot edit this content"})
		c.Abort()
	}
}

func CanPublishContent() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(*models.User)

		if user.Role == models.RoleAdmin || user.Role == models.RoleReviewer {
			c.Next()
			return
		}

		contentId := c.Param("id")
		if contentId == "" {
			contentId = c.Param("contentId")
		}

		permKey := user.ID + ":" + contentId
		permValue, ok := models.Store.Permissions.Load(permKey)
		if ok {
			perm := permValue.(*models.Permission)
			if perm.CanPublish {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "Cannot publish this content"})
		c.Abort()
	}
}

func GetPermissions(c *gin.Context) {
	user := c.MustGet("user").(*models.User)
	contentId := c.Query("contentId")

	var permissions []*models.Permission
	models.Store.Permissions.Range(func(key, value interface{}) bool {
		perm := value.(*models.Permission)
		if user.Role == models.RoleAdmin {
			if contentId == "" || perm.ContentID == contentId {
				permissions = append(permissions, perm)
			}
		} else {
			if perm.UserID == user.ID {
				permissions = append(permissions, perm)
			}
		}
		return true
	})

	c.JSON(http.StatusOK, permissions)
}

type SetPermissionRequest struct {
	UserID     string `json:"userId"`
	ContentID  string `json:"contentId"`
	CanEdit    bool   `json:"canEdit"`
	CanPublish bool   `json:"canPublish"`
}

func SetPermission(c *gin.Context) {
	var req SetPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	permKey := req.UserID + ":" + req.ContentID
	perm := &models.Permission{
		UserID:     req.UserID,
		ContentID:  req.ContentID,
		CanEdit:    req.CanEdit,
		CanPublish: req.CanPublish,
	}

	models.Store.Permissions.Store(permKey, perm)
	c.JSON(http.StatusOK, perm)
}

func DeletePermission(c *gin.Context) {
	user := c.MustGet("user").(*models.User)
	if user.Role != models.RoleAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only admin can delete permissions"})
		return
	}

	userId := c.Query("userId")
	contentId := c.Query("contentId")

	if userId == "" || contentId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId and contentId are required"})
		return
	}

	permKey := userId + ":" + contentId
	models.Store.Permissions.Delete(permKey)

	c.JSON(http.StatusOK, gin.H{"message": "Permission deleted"})
}
