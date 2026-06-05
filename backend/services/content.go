package services

import (
	"cms-backend/models"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CreateContentRequest struct {
	Title         string                `json:"title"`
	Slug          string                `json:"slug"`
	Type          models.ContentType    `json:"type"`
	CategoryID    string                `json:"categoryId"`
	Body          string                `json:"body"`
	LandingFields *models.LandingFields `json:"landingFields,omitempty"`
	ScheduledAt   *time.Time            `json:"scheduledAt,omitempty"`
}

type UpdateContentRequest struct {
	Title         string                `json:"title"`
	Slug          string                `json:"slug"`
	CategoryID    string                `json:"categoryId"`
	Body          string                `json:"body"`
	Status        models.ContentStatus  `json:"status"`
	LandingFields *models.LandingFields `json:"landingFields,omitempty"`
	ScheduledAt   *time.Time            `json:"scheduledAt,omitempty"`
	IsPinned      bool                  `json:"isPinned"`
}

type BatchOperationRequest struct {
	IDs     []string `json:"ids"`
	Action  string   `json:"action"`
}

func GetContents(c *gin.Context) {
	status := c.Query("status")
	categoryId := c.Query("categoryId")
	contentType := c.Query("type")
	includeTrash := c.Query("trash") == "true"

	var contents []*models.Content
	models.Store.Contents.Range(func(key, value interface{}) bool {
		content := value.(*models.Content)
		if content.IsDeleted && !includeTrash {
			return true
		}
		if !content.IsDeleted && includeTrash {
			return true
		}
		if status != "" && string(content.Status) != status {
			return true
		}
		if categoryId != "" && content.CategoryID != categoryId {
			return true
		}
		if contentType != "" && string(content.Type) != contentType {
			return true
		}
		contents = append(contents, content)
		return true
	})

	sort.Slice(contents, func(i, j int) bool {
		if contents[i].IsPinned != contents[j].IsPinned {
			return contents[i].IsPinned
		}
		return contents[i].UpdatedAt.After(contents[j].UpdatedAt)
	})

	c.JSON(http.StatusOK, contents)
}

func GetContent(c *gin.Context) {
	id := c.Param("id")
	value, ok := models.Store.Contents.Load(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Content not found"})
		return
	}

	content := value.(*models.Content)
	content.ViewCount++
	models.Store.Contents.Store(id, content)

	c.JSON(http.StatusOK, content)
}

func CreateContent(c *gin.Context) {
	user := c.MustGet("user").(*models.User)
	var req CreateContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()
	contentId := uuid.New().String()

	content := &models.Content{
		ID:             contentId,
		Title:          req.Title,
		Slug:           req.Slug,
		Type:           req.Type,
		CategoryID:     req.CategoryID,
		Status:         models.StatusDraft,
		CurrentVersion: 1,
		AuthorID:       user.ID,
		AuthorName:     user.Username,
		CreatedAt:      now,
		UpdatedAt:      now,
		ScheduledAt:    req.ScheduledAt,
		ViewCount:      0,
		IsPinned:       false,
		IsDeleted:      false,
		LandingFields:  req.LandingFields,
	}
	models.Store.Contents.Store(contentId, content)

	version := &models.Version{
		ID:            uuid.New().String(),
		ContentID:     contentId,
		VersionNumber: 1,
		Title:         req.Title,
		Body:          req.Body,
		AuthorID:      user.ID,
		AuthorName:    user.Username,
		CreatedAt:     now,
	}
	models.Store.Versions.Store(version.ID, version)

	c.JSON(http.StatusCreated, content)
}

func UpdateContent(c *gin.Context) {
	user := c.MustGet("user").(*models.User)
	id := c.Param("id")
	var req UpdateContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	value, ok := models.Store.Contents.Load(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Content not found"})
		return
	}
	content := value.(*models.Content)

	if req.Status != "" {
		content.Status = req.Status
		if req.Status == models.StatusPublished {
			now := time.Now()
			content.PublishedAt = &now
		}
	}

	newVersion := content.CurrentVersion + 1
	content.CurrentVersion = newVersion
	content.Title = req.Title
	content.Slug = req.Slug
	content.CategoryID = req.CategoryID
	content.UpdatedAt = time.Now()
	content.ScheduledAt = req.ScheduledAt
	content.IsPinned = req.IsPinned
	if req.LandingFields != nil {
		content.LandingFields = req.LandingFields
	}

	models.Store.Contents.Store(id, content)

	version := &models.Version{
		ID:            uuid.New().String(),
		ContentID:     id,
		VersionNumber: newVersion,
		Title:         req.Title,
		Body:          req.Body,
		AuthorID:      user.ID,
		AuthorName:    user.Username,
		CreatedAt:     time.Now(),
	}
	models.Store.Versions.Store(version.ID, version)

	c.JSON(http.StatusOK, content)
}

func PublishContent(c *gin.Context) {
	id := c.Param("id")
	value, ok := models.Store.Contents.Load(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Content not found"})
		return
	}

	content := value.(*models.Content)
	content.Status = models.StatusPublished
	now := time.Now()
	content.PublishedAt = &now
	content.UpdatedAt = now

	models.Store.Contents.Store(id, content)
	c.JSON(http.StatusOK, content)
}

func DeleteContent(c *gin.Context) {
	id := c.Param("id")
	value, ok := models.Store.Contents.Load(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Content not found"})
		return
	}

	content := value.(*models.Content)
	content.IsDeleted = true
	now := time.Now()
	content.DeletedAt = &now
	content.Status = models.StatusTrash

	models.Store.Contents.Store(id, content)
	c.JSON(http.StatusOK, gin.H{"message": "Content moved to trash"})
}

func RestoreContent(c *gin.Context) {
	id := c.Param("id")
	value, ok := models.Store.Contents.Load(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Content not found"})
		return
	}

	content := value.(*models.Content)
	content.IsDeleted = false
	content.DeletedAt = nil
	content.Status = models.StatusDraft

	models.Store.Contents.Store(id, content)
	c.JSON(http.StatusOK, content)
}

func PermanentDeleteContent(c *gin.Context) {
	id := c.Param("id")
	models.Store.Contents.Delete(id)

	var versionIdsToDelete []string
	models.Store.Versions.Range(func(key, value interface{}) bool {
		version := value.(*models.Version)
		if version.ContentID == id {
			versionIdsToDelete = append(versionIdsToDelete, key.(string))
		}
		return true
	})
	for _, vid := range versionIdsToDelete {
		models.Store.Versions.Delete(vid)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Content permanently deleted"})
}

func BatchOperation(c *gin.Context) {
	var req BatchOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()
	for _, id := range req.IDs {
		value, ok := models.Store.Contents.Load(id)
		if !ok {
			continue
		}
		content := value.(*models.Content)

		switch req.Action {
		case "publish":
			content.Status = models.StatusPublished
			content.PublishedAt = &now
		case "offline":
			content.Status = models.StatusOffline
		case "delete":
			content.IsDeleted = true
			content.DeletedAt = &now
			content.Status = models.StatusTrash
		}
		content.UpdatedAt = now
		models.Store.Contents.Store(id, content)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Batch operation completed"})
}

func FilterSensitiveWords(text string) bool {
	for _, word := range models.Store.SensitiveWords {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

func CleanupOldTrash() {
	models.Store.mu.Lock()
	defer models.Store.mu.Unlock()

	threshold := time.Now().AddDate(0, 0, -30)
	var idsToDelete []string

	models.Store.Contents.Range(func(key, value interface{}) bool {
		content := value.(*models.Content)
		if content.IsDeleted && content.DeletedAt != nil && content.DeletedAt.Before(threshold) {
			idsToDelete = append(idsToDelete, key.(string))
		}
		return true
	})

	for _, id := range idsToDelete {
		models.Store.Contents.Delete(id)
	}
}

func CheckScheduledPublish() {
	now := time.Now()
	models.Store.Contents.Range(func(key, value interface{}) bool {
		content := value.(*models.Content)
		if content.ScheduledAt != nil && content.ScheduledAt.Before(now) && content.Status != models.StatusPublished {
			content.Status = models.StatusPublished
			content.PublishedAt = &now
			models.Store.Contents.Store(key, content)
		}
		return true
	})
}
