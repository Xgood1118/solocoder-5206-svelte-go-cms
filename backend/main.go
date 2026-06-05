package main

import (
	"cms-backend/models"
	"cms-backend/services"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func main() {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.Static("/uploads", "./uploads")

	r.Use(services.AuthMiddleware())

	initSampleData()

	api := r.Group("/api/v1")
	{
		contents := api.Group("/contents")
		{
			contents.GET("", services.GetContents)
			contents.GET("/:id", services.GetContent)
			contents.POST("", services.RequireRole(models.RoleEditor, models.RoleAdmin, models.RoleReviewer), services.CreateContent)
			contents.PUT("/:id", services.CanEditContent(), services.UpdateContent)
			contents.POST("/:id/publish", services.CanPublishContent(), services.PublishContent)
			contents.DELETE("/:id", services.CanEditContent(), services.DeleteContent)
			contents.POST("/:id/restore", services.RequireRole(models.RoleAdmin, models.RoleReviewer), services.RestoreContent)
			contents.DELETE("/:id/permanent", services.RequireRole(models.RoleAdmin), services.PermanentDeleteContent)
			contents.POST("/batch", services.RequireRole(models.RoleAdmin, models.RoleReviewer), services.BatchOperation)

			contents.GET("/:contentId/comments", services.GetComments)
			contents.POST("/:contentId/comments", services.CreateComment)
			contents.POST("/comments/:commentId/approve", services.RequireRole(models.RoleAdmin, models.RoleReviewer), services.ApproveComment)
			contents.DELETE("/comments/:commentId", services.DeleteComment)
			contents.POST("/comments/:commentId/like", services.LikeComment)
		}

		versions := api.Group("/versions")
		{
			versions.GET("/:contentId", services.GetVersions)
			versions.GET("/version/:versionId", services.GetVersion)
			versions.POST("/:contentId/switch", services.CanEditContent(), services.SwitchToVersion)
		}

		permissions := api.Group("/permissions")
		{
			permissions.GET("", services.GetPermissions)
			permissions.POST("", services.RequireRole(models.RoleAdmin), services.SetPermission)
			permissions.DELETE("", services.RequireRole(models.RoleAdmin), services.DeletePermission)
		}

		categories := api.Group("/categories")
		{
			categories.GET("", services.GetCategories)
			categories.GET("/:id", services.GetCategory)
			categories.GET("/:id/contents", services.GetCategoryContents)
			categories.POST("", services.RequireRole(models.RoleAdmin), services.CreateCategory)
			categories.PUT("/:id", services.RequireRole(models.RoleAdmin), services.UpdateCategory)
			categories.DELETE("/:id", services.RequireRole(models.RoleAdmin), services.DeleteCategory)
			categories.POST("/merge", services.RequireRole(models.RoleAdmin), services.MergeCategories)
		}

		api.POST("/upload/image", services.UploadImage)
		api.GET("/comments/pending", services.GetPendingComments)
	}

	services.StartScheduledTasks()

	r.Run(":8080")
}

func initSampleData() {
	now := time.Now()

	cat1 := &models.Category{
		ID:         uuid.New().String(),
		Name:       "技术博客",
		Slug:       "tech",
		ParentID:   "",
		SortWeight: 100,
	}
	cat2 := &models.Category{
		ID:         uuid.New().String(),
		Name:       "Go 语言",
		Slug:       "golang",
		ParentID:   cat1.ID,
		SortWeight: 50,
	}
	cat3 := &models.Category{
		ID:         uuid.New().String(),
		Name:       "产品动态",
		Slug:       "product",
		ParentID:   "",
		SortWeight: 90,
	}
	models.Store.Categories.Store(cat1.ID, cat1)
	models.Store.Categories.Store(cat2.ID, cat2)
	models.Store.Categories.Store(cat3.ID, cat3)

	content1 := &models.Content{
		ID:             uuid.New().String(),
		Title:          "欢迎使用 CMS 系统",
		Slug:           "welcome-cms",
		Type:           models.TypeArticle,
		CategoryID:     cat1.ID,
		Status:         models.StatusPublished,
		CurrentVersion: 1,
		AuthorID:       "admin-001",
		AuthorName:     "管理员",
		CreatedAt:      now,
		UpdatedAt:      now,
		PublishedAt:    &now,
		ViewCount:      42,
		IsPinned:       true,
		IsDeleted:      false,
	}
	models.Store.Contents.Store(content1.ID, content1)

	version1 := &models.Version{
		ID:            uuid.New().String(),
		ContentID:     content1.ID,
		VersionNumber: 1,
		Title:         "欢迎使用 CMS 系统",
		Body:          "# 欢迎使用\n\n这是一个基于 SvelteKit 和 Go Gin 的轻量级 CMS 系统。\n\n## 功能特性\n\n- 内容版本管理\n- 权限控制\n- 分类管理\n- 评论系统\n- 图片上传\n",
		AuthorID:      "admin-001",
		AuthorName:    "管理员",
		CreatedAt:     now,
	}
	models.Store.Versions.Store(version1.ID, version1)

	content2 := &models.Content{
		ID:             uuid.New().String(),
		Title:          "产品落地页示例",
		Slug:           "product-landing",
		Type:           models.TypeLanding,
		CategoryID:     cat3.ID,
		Status:         models.StatusPublished,
		CurrentVersion: 1,
		AuthorID:       "admin-001",
		AuthorName:     "管理员",
		CreatedAt:      now,
		UpdatedAt:      now,
		PublishedAt:    &now,
		ViewCount:      128,
		IsPinned:       false,
		IsDeleted:      false,
		LandingFields: &models.LandingFields{
			BannerImageURL: "https://picsum.photos/1200/400",
			CTAText:        "立即体验",
			CTALink:        "https://example.com/signup",
			ABTestGroupID:  "group-a",
		},
	}
	models.Store.Contents.Store(content2.ID, content2)

	version2 := &models.Version{
		ID:            uuid.New().String(),
		ContentID:     content2.ID,
		VersionNumber: 1,
		Title:         "产品落地页示例",
		Body:          "# 全新产品发布\n\n我们很高兴宣布新产品正式发布！\n\n## 核心优势\n\n1. 高性能\n2. 易用性\n3. 安全性\n",
		AuthorID:      "admin-001",
		AuthorName:    "管理员",
		CreatedAt:     now,
	}
	models.Store.Versions.Store(version2.ID, version2)
}
