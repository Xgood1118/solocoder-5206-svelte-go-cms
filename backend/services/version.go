package services

import (
	"cms-backend/models"
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SwitchVersionRequest struct {
	VersionID string `json:"versionId"`
}

func GetVersions(c *gin.Context) {
	contentId := c.Param("contentId")

	var versions []*models.Version
	models.Store.Versions.Range(func(key, value interface{}) bool {
		version := value.(*models.Version)
		if version.ContentID == contentId {
			versions = append(versions, version)
		}
		return true
	})

	sort.Slice(versions, func(i, j int) bool {
		return versions[i].VersionNumber > versions[j].VersionNumber
	})

	c.JSON(http.StatusOK, versions)
}

func GetVersion(c *gin.Context) {
	versionId := c.Param("versionId")

	value, ok := models.Store.Versions.Load(versionId)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Version not found"})
		return
	}

	c.JSON(http.StatusOK, value.(*models.Version))
}

func SwitchToVersion(c *gin.Context) {
	user := c.MustGet("user").(*models.User)
	contentId := c.Param("contentId")

	var req SwitchVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	value, ok := models.Store.Versions.Load(req.VersionID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Target version not found"})
		return
	}
	targetVersion := value.(*models.Version)

	if targetVersion.ContentID != contentId {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Version does not belong to this content"})
		return
	}

	contentValue, ok := models.Store.Contents.Load(contentId)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Content not found"})
		return
	}
	content := contentValue.(*models.Content)

	newVersionNum := content.CurrentVersion + 1
	content.CurrentVersion = newVersionNum
	content.Title = targetVersion.Title
	content.UpdatedAt = time.Now()

	models.Store.Contents.Store(contentId, content)

	newVersion := &models.Version{
		ID:            uuid.New().String(),
		ContentID:     contentId,
		VersionNumber: newVersionNum,
		Title:         targetVersion.Title,
		Body:          targetVersion.Body,
		AuthorID:      user.ID,
		AuthorName:    user.Username,
		CreatedAt:     time.Now(),
	}
	models.Store.Versions.Store(newVersion.ID, newVersion)

	c.JSON(http.StatusOK, gin.H{
		"message": "Switched to version (created new version based on target)",
		"version": newVersion,
	})
}
