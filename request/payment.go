package request

type CreateJoiningFeeOrderRequest struct {
	StreamerID string `json:"streamer_id" binding:"required"`
}

type PaymentVerificationRequest struct {
	PaymentID   string `json:"payment_id" binding:"required"`
	OrderID     string `json:"order_id" binding:"required"`
	Signature   string `json:"signature" binding:"required"`
	PaymentType string `json:"payment_type" binding:"required"`
}

type PaymentHistoryRequest struct {
	UserID      string `json:"user_id,omitempty"`
	StreamID    string `json:"stream_id,omitempty"`
	StreamerID  string `json:"streamer_id,omitempty"`
	PaymentType string `json:"payment_type,omitempty"`
	Status      string `json:"status,omitempty"`
	Page        int    `json:"page"`
	Limit       int    `json:"limit"`
}

// Super Chat specific requests
type CreateSuperChatRequest struct {
	StreamID   string  `json:"stream_id" binding:"required"`
	ViewerName string  `json:"viewer_name" binding:"required,min=2,max=50"`
	Message    string  `json:"message" binding:"required,min=1,max=200"`
	Amount     float64 `json:"amount" binding:"required,min=10,max=10000"`
}

type VerifyPaymentRequest struct {
	RazorpayOrderID   string `json:"razorpay_order_id" binding:"required"`
	RazorpayPaymentID string `json:"razorpay_payment_id" binding:"required"`
	RazorpaySignature string `json:"razorpay_signature" binding:"required"`
}

type RefundSuperChatRequest struct {
	Reason string `json:"reason" binding:"required,min=5,max=200"`
}
