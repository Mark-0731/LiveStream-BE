package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StreamStatus string

const (
	StreamStatusLive  StreamStatus = "live"  // Currently streaming
	StreamStatusEnded StreamStatus = "ended" // Stream finished
)

type Stream struct {
	ID           primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	StreamerID   primitive.ObjectID `json:"streamer_id" bson:"streamer_id"`
	StreamerName string             `json:"streamer_name,omitempty" bson:"-"` // Populated from lookup, not stored
	Title        string             `json:"title" bson:"title"`
	Description  string             `json:"description" bson:"description"`
	StreamKey    string             `json:"stream_key" bson:"stream_key"`

	// Stream status
	Status    StreamStatus `json:"status" bson:"status"`                   // live, ended
	IsLive    bool         `json:"is_live" bson:"is_live"`                 // Current live status
	StartedAt *time.Time   `json:"started_at,omitempty" bson:"started_at"` // When stream started
	EndedAt   *time.Time   `json:"ended_at,omitempty" bson:"ended_at"`     // When stream ended

	// Stream metrics
	ViewerCount int     `json:"viewer_count" bson:"viewer_count"`
	TotalEarned float64 `json:"total_earned" bson:"total_earned"`

	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

// StreamWithDetails includes additional details for API responses
type StreamWithDetails struct {
	Stream       `bson:",inline"`
	StreamerInfo User `json:"streamer_info,omitempty" bson:"streamer_info,omitempty"`
}
