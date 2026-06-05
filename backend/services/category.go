package services

import (
	"cms-backend/models"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CreateCategoryRequest struct {
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	ParentID   string `json:"parentId"`
	SortWeight int    `json:"sortWeight"`
}

type UpdateCategoryRequest struct {
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	ParentID   string `json:"parentId"`
	SortWeight int    `json:"sortWeight"`
}

type MergeCategoryRequest struct {
	SourceCategoryID string `json:"sourceCategoryId"`
	TargetCategoryID string `json:"targetCategoryId"`
}

func GetCategories(c *gin.Context) {
	flat := c.Query("flat") == "true"

	var categories []*models.Category
	models.Store.Categories.Range(func(key, value interface{}) bool {
		cat := value.(*models.Category)
		categories = append(categories, cat)
		return true
	})

	sort.Slice(categories, func(i, j int) bool {
		return categories[i].SortWeight > categories[j].SortWeight
	})

	if flat {
		c.JSON(http.StatusOK, categories)
		return
	}

	tree := buildCategoryTree(categories)
	c.JSON(http.StatusOK, tree)
}

func buildCategoryTree(categories []*models.Category) []models.Category {
	catMap := make(map[string]*models.Category)
	for _, cat := range categories {
		catMap[cat.ID] = cat
	}

	var root []models.Category
	for _, cat := range categories {
		if cat.ParentID == "" {
			rootCat := *cat
			rootCat.Children = getChildren(cat.ID, catMap)
			root = append(root, rootCat)
		}
	}
	return root
}

func getChildren(parentID string, catMap map[string]*models.Category) []models.Category {
	var children []models.Category
	for _, cat := range catMap {
		if cat.ParentID == parentID {
			child := *cat
			child.Children = getChildren(cat.ID, catMap)
			children = append(children, child)
		}
	}
	sort.Slice(children, func(i, j int) bool {
		return children[i].SortWeight > children[j].SortWeight
	})
	return children
}

func GetCategory(c *gin.Context) {
	id := c.Param("id")
	value, ok := models.Store.Categories.Load(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}
	c.JSON(http.StatusOK, value.(*models.Category))
}

func CreateCategory(c *gin.Context) {
	var req CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category := &models.Category{
		ID:         uuid.New().String(),
		Name:       req.Name,
		Slug:       req.Slug,
		ParentID:   req.ParentID,
		SortWeight: req.SortWeight,
	}
	models.Store.Categories.Store(category.ID, category)
	c.JSON(http.StatusCreated, category)
}

func UpdateCategory(c *gin.Context) {
	id := c.Param("id")
	value, ok := models.Store.Categories.Load(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	var req UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category := value.(*models.Category)
	category.Name = req.Name
	category.Slug = req.Slug
	category.ParentID = req.ParentID
	category.SortWeight = req.SortWeight

	models.Store.Categories.Store(id, category)
	c.JSON(http.StatusOK, category)
}

func DeleteCategory(c *gin.Context) {
	id := c.Param("id")
	models.Store.Categories.Delete(id)

	models.Store.Categories.Range(func(key, value interface{}) bool {
		cat := value.(*models.Category)
		if cat.ParentID == id {
			cat.ParentID = ""
			models.Store.Categories.Store(key, cat)
		}
		return true
	})

	c.JSON(http.StatusOK, gin.H{"message": "Category deleted"})
}

func MergeCategories(c *gin.Context) {
	var req MergeCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, ok := models.Store.Categories.Load(req.TargetCategoryID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Target category not found"})
		return
	}

	models.Store.Contents.Range(func(key, value interface{}) bool {
		content := value.(*models.Content)
		if content.CategoryID == req.SourceCategoryID {
			content.CategoryID = req.TargetCategoryID
			models.Store.Contents.Store(key, content)
		}
		return true
	})

	models.Store.Categories.Delete(req.SourceCategoryID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Categories merged successfully",
		"targetCategoryId": req.TargetCategoryID,
	})
}

func GetCategoryContents(c *gin.Context) {
	categoryId := c.Param("id")

	var contents []*models.Content
	models.Store.Contents.Range(func(key, value interface{}) bool {
		content := value.(*models.Content)
		if content.CategoryID == categoryId && content.Status == models.StatusPublished && !content.IsDeleted {
			contents = append(contents, content)
		}
		return true
	})

	sort.Slice(contents, func(i, j int) bool {
		if contents[i].IsPinned != contents[j].IsPinned {
			return contents[i].IsPinned
		}
		return contents[i].PublishedAt.After(*contents[j].PublishedAt)
	})

	c.JSON(http.StatusOK, contents)
}
