package models

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user in the system
type User struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	Email        string     `json:"email" db:"email"`
	PasswordHash string     `json:"-" db:"password_hash"` // Never expose in JSON
	Name         string     `json:"name" db:"name"`
	AvatarURL    *string    `json:"avatar_url" db:"avatar_url"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// Organization represents a workspace/team
type Organization struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	Name      string     `json:"name" db:"name"`
	Slug      string     `json:"slug" db:"slug"`
	Settings  JSONMap    `json:"settings" db:"settings"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
}

// OrgMember represents a user's membership in an organization
type OrgMember struct {
	OrgID       uuid.UUID `json:"org_id" db:"org_id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	Role        string    `json:"role" db:"role"` // admin, editor, viewer
	Permissions JSONMap   `json:"permissions" db:"permissions"`
	JoinedAt    time.Time `json:"joined_at" db:"joined_at"`
}

// Document represents a document or folder
type Document struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	OrgID       uuid.UUID  `json:"org_id" db:"org_id"`
	ParentID    *uuid.UUID `json:"parent_id" db:"parent_id"`
	Title       string     `json:"title" db:"title"`
	Content     string     `json:"content" db:"content"`
	ContentType string     `json:"content_type" db:"content_type"` // markdown, richtext
	IsFolder    bool       `json:"is_folder" db:"is_folder"`
	Tags        []string   `json:"tags" db:"tags"`
	CreatedBy   uuid.UUID  `json:"created_by" db:"created_by"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// DocumentVersion represents a historical version of a document
type DocumentVersion struct {
	ID        uuid.UUID `json:"id" db:"id"`
	DocID     uuid.UUID `json:"doc_id" db:"doc_id"`
	Content   string    `json:"content" db:"content"`
	Version   int       `json:"version" db:"version"`
	CreatedBy uuid.UUID `json:"created_by" db:"created_by"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// AISettings stores AI provider configuration per organization
type AISettings struct {
	OrgID           uuid.UUID `json:"org_id" db:"org_id"`
	Provider        string    `json:"provider" db:"provider"` // openai, anthropic, ollama
	APIKeyEncrypted string    `json:"-" db:"api_key_encrypted"`
	Model           string    `json:"model" db:"model"`
	Settings        JSONMap   `json:"settings" db:"settings"`
}

// JSONMap is a helper type for JSONB columns
type JSONMap map[string]interface{}
