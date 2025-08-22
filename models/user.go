package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserRole string

const (
	RoleStreamer UserRole = "streamer"
	RoleViewer   UserRole = "viewer"
	RoleAdmin    UserRole = "admin"
)

type User struct {
	ID                primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Username          string             `json:"username" bson:"username"`
	Email             string             `json:"email" bson:"email"`
	Password          string             `json:"password" bson:"password"`
	Role              UserRole           `json:"role" bson:"role"` // "streamer", "viewer", or "admin"
	Balance           float64            `json:"balance" bson:"balance"`
	HasPaidJoiningFee bool               `json:"has_paid_joining_fee" bson:"has_paid_joining_fee"` // One-time joining fee for streamers
	JoiningFeePaidAt  *time.Time         `json:"joining_fee_paid_at,omitempty" bson:"joining_fee_paid_at,omitempty"`
	CreatedAt         time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at" bson:"updated_at"`
}

// HasRole checks if user has the specified role
func (u *User) HasRole(role UserRole) bool {
	return u.Role == role
}

// IsAdmin checks if user is admin
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// IsStreamer checks if user is streamer
func (u *User) IsStreamer() bool {
	return u.Role == RoleStreamer
}

// CanAccessAdminData checks if user can access admin data
func (u *User) CanAccessAdminData() bool {
	return u.Role == RoleAdmin
}

// CanAccessStreamerData checks if user can access streamer data
func (u *User) CanAccessStreamerData(streamerID primitive.ObjectID) bool {
	return u.Role == RoleAdmin || (u.Role == RoleStreamer && u.ID == streamerID)
}

// CanCreateStreams checks if streamer has paid joining fee and can create streams
func (u *User) CanCreateStreams() bool {
	if u.Role != RoleStreamer {
		return false
	}
	return u.HasPaidJoiningFee
}

// NeedsJoiningFeePayment checks if streamer needs to pay joining fee
func (u *User) NeedsJoiningFeePayment() bool {
	return u.Role == RoleStreamer && !u.HasPaidJoiningFee
}
