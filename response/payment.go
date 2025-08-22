package response

import (
	"live-be/models"
	"time"
)

type PaymentOrderResponse struct {
	OrderID     string  `json:"order_id"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	PaymentType string  `json:"payment_type"`
	StreamID    string  `json:"stream_id,omitempty"`
	Message     string  `json:"message"`
}

type PaymentVerificationResponse struct {
	Success       bool           `json:"success"`
	Message       string         `json:"message"`
	PaymentID     string         `json:"payment_id,omitempty"`
	StreamID      string         `json:"stream_id,omitempty"`
	StreamKey     string         `json:"stream_key,omitempty"`     // For streaming charge payments
	StreamingURLs *StreamingURLs `json:"streaming_urls,omitempty"` // URLs for OBS and viewers
}

type StreamingURLs struct {
	RTMP   string `json:"rtmp_url"`   // For OBS streaming
	HLS    string `json:"hls_url"`    // For web viewers
	WebRTC string `json:"webrtc_url"` // For low-latency viewers
	RTSP   string `json:"rtsp_url"`   // For RTSP viewers
}

type PaymentHistoryResponse struct {
	Payments   []PaymentDetail `json:"payments"`
	Total      int             `json:"total"`
	Page       int             `json:"page"`
	Limit      int             `json:"limit"`
	TotalPages int             `json:"total_pages"`
}

type PaymentDetail struct {
	ID              string    `json:"id"`
	PaymentID       string    `json:"payment_id"`
	PaymentType     string    `json:"payment_type"`
	PayerName       string    `json:"payer_name"`
	StreamTitle     string    `json:"stream_title"`
	StreamerName    string    `json:"streamer_name"`
	Amount          float64   `json:"amount"`
	StreamerEarning float64   `json:"streamer_earning"`
	AdminEarning    float64   `json:"admin_earning"`
	Message         string    `json:"message,omitempty"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}

type PaymentSummaryResponse struct {
	Summary models.PaymentSummary `json:"summary"`
	Recent  []PaymentDetail       `json:"recent_payments"`
}

type UserPaymentStatsResponse struct {
	UserStats      models.UserPaymentHistory `json:"user_stats"`
	RecentPayments []PaymentDetail           `json:"recent_payments"`
}

type StreamerEarningsResponse struct {
	EarningsStats  models.StreamerEarnings `json:"earnings_stats"`
	RecentEarnings []PaymentDetail         `json:"recent_earnings"`
}

type AdminDashboardResponse struct {
	TotalRevenue     float64                   `json:"total_revenue"`
	AdminEarnings    float64                   `json:"admin_earnings"`
	StreamerEarnings float64                   `json:"streamer_earnings"`
	TotalStreams     int                       `json:"total_streams"`
	ActiveStreams    int                       `json:"active_streams"`
	TotalSuperChats  int                       `json:"total_super_chats"`
	TopStreamers     []models.StreamerEarnings `json:"top_streamers"`
	RecentPayments   []PaymentDetail           `json:"recent_payments"`
	PaymentsByType   map[string]float64        `json:"payments_by_type"`
}

// Super Chat specific responses
type SuperChatOrderResponse struct {
	SuperChatID     string    `json:"superchat_id"`
	StreamID        string    `json:"stream_id"`
	StreamTitle     string    `json:"stream_title"`
	ViewerName      string    `json:"viewer_name"`
	Message         string    `json:"message"`
	Amount          float64   `json:"amount"`
	StreamerShare   float64   `json:"streamer_share"`
	AdminShare      float64   `json:"admin_share"`
	RazorpayOrderID string    `json:"razorpay_order_id"`
	RazorpayKeyID   string    `json:"razorpay_key_id"`
	Currency        string    `json:"currency"`
	AmountInPaise   int       `json:"amount_in_paise"`
	HighlightColor  string    `json:"highlight_color"`
	DisplayDuration int       `json:"display_duration"`
	CreatedAt       time.Time `json:"created_at"`
}

type SuperChatEarningsResponse struct {
	StreamerID    string  `json:"streamer_id"`
	StartDate     string  `json:"start_date,omitempty"`
	EndDate       string  `json:"end_date,omitempty"`
	TotalAmount   float64 `json:"total_amount"`
	TotalEarned   float64 `json:"total_earned"`
	TotalCount    int64   `json:"total_count"`
	AverageAmount float64 `json:"average_amount"`
}

type SuperChatStatsResponse struct {
	StartDate             string  `json:"start_date,omitempty"`
	EndDate               string  `json:"end_date,omitempty"`
	TotalAmount           float64 `json:"total_amount"`
	TotalStreamerEarnings float64 `json:"total_streamer_earnings"`
	TotalPlatformEarnings float64 `json:"total_platform_earnings"`
	TotalCount            int64   `json:"total_count"`
	AverageAmount         float64 `json:"average_amount"`
	MaxAmount             float64 `json:"max_amount"`
	MinAmount             float64 `json:"min_amount"`
}

// Chat related responses
type ChatMessageResponse struct {
	ID              string    `json:"id"`
	StreamID        string    `json:"stream_id"`
	Username        string    `json:"username"`
	Message         string    `json:"message"`
	ChatType        string    `json:"chat_type"`
	Timestamp       time.Time `json:"timestamp"`
	UserID          *string   `json:"user_id,omitempty"`
	Amount          *float64  `json:"amount,omitempty"`
	HighlightColor  *string   `json:"highlight_color,omitempty"`
	DisplayDuration *int      `json:"display_duration,omitempty"`
	IsDeleted       bool      `json:"is_deleted"`
}

type ChatHistoryResponse struct {
	Messages []ChatMessageResponse `json:"messages"`
	Total    int64                 `json:"total"`
	Page     int                   `json:"page"`
	Limit    int                   `json:"limit"`
	HasMore  bool                  `json:"has_more"`
	OldestID *string               `json:"oldest_id,omitempty"`
	NewestID *string               `json:"newest_id,omitempty"`
}

type ChatStatsResponse struct {
	StreamID                 string  `json:"stream_id"`
	TotalMessages            int64   `json:"total_messages"`
	RegularMessages          int64   `json:"regular_messages"`
	SuperChatMessages        int64   `json:"superchat_messages"`
	SystemMessages           int64   `json:"system_messages"`
	DeletedMessages          int64   `json:"deleted_messages"`
	ActiveUsers              int64   `json:"active_users"`
	TotalSuperChatAmount     float64 `json:"total_superchat_amount"`
	AverageMessagesPerMinute float64 `json:"avg_messages_per_minute"`
}
