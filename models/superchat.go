package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SuperChat struct {
	ID            primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	StreamID      primitive.ObjectID `json:"stream_id" bson:"stream_id"`
	StreamerID    primitive.ObjectID `json:"streamer_id" bson:"streamer_id"`
	ViewerName    string             `json:"viewer_name" bson:"viewer_name"`
	Message       string             `json:"message" bson:"message"`
	Amount        float64            `json:"amount" bson:"amount"`
	StreamerShare float64            `json:"streamer_share" bson:"streamer_share"` // 40%
	AdminShare    float64            `json:"admin_share" bson:"admin_share"`       // 60%
	PaymentID     string             `json:"payment_id" bson:"payment_id"`
	PaymentStatus string             `json:"payment_status" bson:"payment_status"`
	CreatedAt     time.Time          `json:"created_at" bson:"created_at"`
}
