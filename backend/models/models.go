package models

import (
	"sync"
	"time"
)

type UserRole string

const (
	RoleEditor   UserRole = "editor"
	RoleReviewer UserRole = "reviewer"
	RoleAdmin    UserRole = "admin"
)

type ContentStatus string

const (
	StatusDraft     ContentStatus = "draft"
	StatusReview    ContentStatus = "review"
	StatusPublished ContentStatus = "published"
	StatusOffline   ContentStatus = "offline"
	StatusTrash     ContentStatus = "trash"
)

type ContentType string

const (
	TypeArticle ContentType = "article"
	TypeLanding ContentType = "landing"
)

type User struct {
	ID       string   `json:"id"`
	Username string   `json:"username"`
	Role     UserRole `json:"role"`
}

type Content struct {
	ID              string         `json:"id"`
	Title           string         `json:"title"`
	Slug            string         `json:"slug"`
	Type            ContentType    `json:"type"`
	CategoryID      string         `json:"categoryId"`
	Status          ContentStatus  `json:"status"`
	CurrentVersion  int            `json:"currentVersion"`
	AuthorID        string         `json:"authorId"`
	AuthorName      string         `json:"authorName"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
	PublishedAt     *time.Time     `json:"publishedAt,omitempty"`
	ScheduledAt     *time.Time     `json:"scheduledAt,omitempty"`
	ViewCount       int            `json:"viewCount"`
	IsPinned        bool           `json:"isPinned"`
	IsDeleted       bool           `json:"isDeleted"`
	DeletedAt       *time.Time     `json:"deletedAt,omitempty"`
	LandingFields   *LandingFields `json:"landingFields,omitempty"`
}

type LandingFields struct {
	BannerImageURL string `json:"bannerImageUrl"`
	CTAText        string `json:"ctaText"`
	CTALink        string `json:"ctaLink"`
	ABTestGroupID  string `json:"abTestGroupId"`
}

type Version struct {
	ID            string    `json:"id"`
	ContentID     string    `json:"contentId"`
	VersionNumber int       `json:"versionNumber"`
	Title         string    `json:"title"`
	Body          string    `json:"body"`
	AuthorID      string    `json:"authorId"`
	AuthorName    string    `json:"authorName"`
	CreatedAt     time.Time `json:"createdAt"`
}

type Category struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Slug     string     `json:"slug"`
	ParentID string     `json:"parentId"`
	SortWeight int      `json:"sortWeight"`
	Children []Category `json:"children,omitempty"`
}

type Permission struct {
	UserID      string   `json:"userId"`
	ContentID   string   `json:"contentId"`
	CanEdit     bool     `json:"canEdit"`
	CanPublish  bool     `json:"canPublish"`
}

type Comment struct {
	ID          string    `json:"id"`
	ContentID   string    `json:"contentId"`
	UserID      string    `json:"userId"`
	Username    string    `json:"username"`
	ParentID    string    `json:"parentId"`
	Content     string    `json:"content"`
	LikeCount   int       `json:"likeCount"`
	LikedBy     []string  `json:"likedBy"`
	IsPending   bool      `json:"isPending"`
	CreatedAt   time.Time `json:"createdAt"`
}

type CommentLike struct {
	CommentID string `json:"commentId"`
	UserID    string `json:"userId"`
}

type DataStore struct {
	Contents      sync.Map
	Versions      sync.Map
	Categories    sync.Map
	Comments      sync.Map
	Permissions   sync.Map
	SensitiveWords []string
	mu            sync.RWMutex
}

var Store = &DataStore{
	SensitiveWords: []string{"敏感词1", "敏感词2", "广告"},
}
