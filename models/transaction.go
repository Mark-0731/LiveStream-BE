package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Transaction struct {
	ID            primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID        primitive.ObjectID `json:"user_id" bson:"user_id"`
	PaymentID     primitive.ObjectID `json:"payment_id" bson:"payment_id"`
	Type          string             `json:"type" bson:"type"` // "credit" or "debit"
	Amount        float64            `json:"amount" bson:"amount"`
	Description   string             `json:"description" bson:"description"`
	BalanceBefore float64            `json:"balance_before" bson:"balance_before"`
	BalanceAfter  float64            `json:"balance_after" bson:"balance_after"`
	CreatedAt     time.Time          `json:"created_at" bson:"created_at"`
}
