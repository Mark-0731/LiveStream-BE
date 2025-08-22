package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type PaymentType string

const (
	PaymentTypeJoiningFee PaymentType = "joining_fee" // One-time 100rs joining fee for streamers
	PaymentTypeSuperChat  PaymentType = "super_chat"  // Super chat from viewers
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

type Payment struct {
	ID              primitive.ObjectID  `json:"id" bson:"_id,omitempty"`
	PaymentID       string              `json:"payment_id" bson:"payment_id"`                   // Razorpay payment ID
	OrderID         string              `json:"order_id" bson:"order_id"`                       // Razorpay order ID
	PaymentType     PaymentType         `json:"payment_type" bson:"payment_type"`               // streaming_charge or super_chat
	PayerID         *primitive.ObjectID `json:"payer_id" bson:"payer_id"`                       // User who paid (null for anonymous super chat)
	PayerName       string              `json:"payer_name" bson:"payer_name"`                   // Name of payer (for anonymous users)
	StreamID        *primitive.ObjectID `json:"stream_id,omitempty" bson:"stream_id,omitempty"` // Which stream this payment is for (null for joining fee)
	StreamerID      primitive.ObjectID  `json:"streamer_id" bson:"streamer_id"`                 // Stream owner
	Amount          float64             `json:"amount" bson:"amount"`                           // Total amount paid
	StreamerEarning float64             `json:"streamer_earning" bson:"streamer_earning"`       // Amount streamer gets
	AdminEarning    float64             `json:"admin_earning" bson:"admin_earning"`             // Amount admin gets
	Message         string              `json:"message" bson:"message"`                         // Super chat message (if applicable)
	Status          PaymentStatus       `json:"status" bson:"status"`
	RazorpayData    RazorpayData        `json:"razorpay_data" bson:"razorpay_data"`
	CreatedAt       time.Time           `json:"created_at" bson:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at" bson:"updated_at"`
}

type RazorpayData struct {
	PaymentID string `json:"payment_id" bson:"payment_id"`
	OrderID   string `json:"order_id" bson:"order_id"`
	Signature string `json:"signature" bson:"signature"`
	Method    string `json:"method" bson:"method"`
	Currency  string `json:"currency" bson:"currency"`
	Amount    int    `json:"amount" bson:"amount"` // Amount in paise
	Status    string `json:"status" bson:"status"`
	CreatedAt int64  `json:"created_at" bson:"created_at"`
}

// PaymentSummary for analytics
type PaymentSummary struct {
	StreamID        primitive.ObjectID `json:"stream_id" bson:"stream_id"`
	StreamerID      primitive.ObjectID `json:"streamer_id" bson:"streamer_id"`
	StreamTitle     string             `json:"stream_title" bson:"stream_title"`
	TotalPayments   int                `json:"total_payments" bson:"total_payments"`
	TotalAmount     float64            `json:"total_amount" bson:"total_amount"`
	StreamerEarned  float64            `json:"streamer_earned" bson:"streamer_earned"`
	AdminEarned     float64            `json:"admin_earned" bson:"admin_earned"`
	SuperChatCount  int                `json:"super_chat_count" bson:"super_chat_count"`
	StreamingCharge float64            `json:"streaming_charge" bson:"streaming_charge"`
}

// UserPaymentHistory for tracking user's payment history
type UserPaymentHistory struct {
	UserID           primitive.ObjectID `json:"user_id" bson:"user_id"`
	Username         string             `json:"username" bson:"username"`
	TotalSpent       float64            `json:"total_spent" bson:"total_spent"`
	StreamingCharges float64            `json:"streaming_charges" bson:"streaming_charges"`
	SuperChatSpent   float64            `json:"super_chat_spent" bson:"super_chat_spent"`
	PaymentCount     int                `json:"payment_count" bson:"payment_count"`
	LastPayment      time.Time          `json:"last_payment" bson:"last_payment"`
}

// StreamerEarnings for tracking streamer's earnings
type StreamerEarnings struct {
	StreamerID      primitive.ObjectID `json:"streamer_id" bson:"streamer_id"`
	Username        string             `json:"username" bson:"username"`
	TotalEarned     float64            `json:"total_earned" bson:"total_earned"`
	SuperChatEarned float64            `json:"super_chat_earned" bson:"super_chat_earned"`
	StreamCount     int                `json:"stream_count" bson:"stream_count"`
	TotalViewers    int                `json:"total_viewers" bson:"total_viewers"`
	LastStream      time.Time          `json:"last_stream" bson:"last_stream"`
}
