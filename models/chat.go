package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ChatType string

const (
	ChatTypeRegular   ChatType = "regular"   // Normal chat message
	ChatTypeSuperChat ChatType = "superchat" // Super chat message
	ChatTypeSystem    ChatType = "system"    // System messages (user joined, etc.)
)

type ChatStatus string

const (
	ChatStatusActive  ChatStatus = "active"  // Message is visible
	ChatStatusDeleted ChatStatus = "deleted" // Message deleted by user/moderator
	ChatStatusBanned  ChatStatus = "banned"  // Message from banned user
)

type Chat struct {
	ID         primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	StreamID   primitive.ObjectID `json:"stream_id" bson:"stream_id"`
	StreamerID primitive.ObjectID `json:"streamer_id" bson:"streamer_id"`

	// User information (can be null for anonymous users)
	UserID   *primitive.ObjectID `json:"user_id,omitempty" bson:"user_id,omitempty"`
	Username string              `json:"username" bson:"username"` // Display name for chat

	// Message content
	Message  string   `json:"message" bson:"message"`
	ChatType ChatType `json:"chat_type" bson:"chat_type"`

	// Super chat specific fields (only populated if chat_type = "superchat")
	SuperChatID     *primitive.ObjectID `json:"superchat_id,omitempty" bson:"superchat_id,omitempty"`
	Amount          *float64            `json:"amount,omitempty" bson:"amount,omitempty"`
	HighlightColor  *string             `json:"highlight_color,omitempty" bson:"highlight_color,omitempty"`
	DisplayDuration *int                `json:"display_duration,omitempty" bson:"display_duration,omitempty"`

	// Message status and moderation
	Status    ChatStatus `json:"status" bson:"status"`
	IsDeleted bool       `json:"is_deleted" bson:"is_deleted"`

	// Moderation fields
	DeletedBy    *primitive.ObjectID `json:"deleted_by,omitempty" bson:"deleted_by,omitempty"`
	DeletedAt    *time.Time          `json:"deleted_at,omitempty" bson:"deleted_at,omitempty"`
	DeleteReason string              `json:"delete_reason,omitempty" bson:"delete_reason,omitempty"`

	// Timestamps
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

// IsSuperChat checks if this chat message is a super chat
func (c *Chat) IsSuperChat() bool {
	return c.ChatType == ChatTypeSuperChat && c.SuperChatID != nil
}

// IsVisible checks if the chat message should be displayed
func (c *Chat) IsVisible() bool {
	return c.Status == ChatStatusActive && !c.IsDeleted
}

// CanDelete checks if a user can delete this message
func (c *Chat) CanDelete(userID primitive.ObjectID, userRole UserRole) bool {
	// User can delete their own message
	if c.UserID != nil && *c.UserID == userID {
		return true
	}
	// Streamer can delete any message in their stream
	if c.StreamerID == userID && userRole == RoleStreamer {
		return true
	}
	// Admin can delete any message
	if userRole == RoleAdmin {
		return true
	}
	return false
}

// ChatMessage represents a chat message for WebSocket broadcasting
type ChatMessage struct {
	ID        string    `json:"id"`
	StreamID  string    `json:"stream_id"`
	Username  string    `json:"username"`
	Message   string    `json:"message"`
	ChatType  ChatType  `json:"chat_type"`
	Timestamp time.Time `json:"timestamp"`
	IsDeleted bool      `json:"is_deleted"`

	// Super chat specific fields (only populated if chat_type = "superchat")
	Amount          *float64 `json:"amount,omitempty"`
	HighlightColor  *string  `json:"highlight_color,omitempty"`
	DisplayDuration *int     `json:"display_duration,omitempty"`

	// User identification (for moderation)
	UserID *string `json:"user_id,omitempty"`
}

// ToChatMessage converts Chat model to ChatMessage for WebSocket
func (c *Chat) ToChatMessage() *ChatMessage {
	msg := &ChatMessage{
		ID:        c.ID.Hex(),
		StreamID:  c.StreamID.Hex(),
		Username:  c.Username,
		Message:   c.Message,
		ChatType:  c.ChatType,
		Timestamp: c.CreatedAt,
		IsDeleted: c.IsDeleted,
	}

	// Add super chat fields if applicable
	if c.IsSuperChat() {
		msg.Amount = c.Amount
		msg.HighlightColor = c.HighlightColor
		msg.DisplayDuration = c.DisplayDuration
	}

	// Add user ID for moderation purposes
	if c.UserID != nil {
		userIDStr := c.UserID.Hex()
		msg.UserID = &userIDStr
	}

	return msg
}
