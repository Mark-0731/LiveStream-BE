package request

// SendChatMessageRequest for sending a regular chat message
type SendChatMessageRequest struct {
	StreamID string `json:"stream_id" binding:"required"`
	Message  string `json:"message" binding:"required,min=1,max=500"`
	Username string `json:"username" binding:"required,min=2,max=50"` // For anonymous users
}

// GetChatMessagesRequest for fetching chat history
type GetChatMessagesRequest struct {
	StreamID string `json:"stream_id" binding:"required"`
	Page     int    `json:"page"`   // Default: 1
	Limit    int    `json:"limit"`  // Default: 50, Max: 100
	Before   string `json:"before"` // Get messages before this message ID (for pagination)
	After    string `json:"after"`  // Get messages after this message ID (for real-time updates)
}

// DeleteChatMessageRequest for deleting/moderating chat messages
type DeleteChatMessageRequest struct {
	Reason string `json:"reason,omitempty"` // Optional reason for deletion
}

// BanUserFromChatRequest for banning users from chat
type BanUserFromChatRequest struct {
	UserID   string `json:"user_id" binding:"required"`
	Username string `json:"username,omitempty"` // Alternative to user_id for anonymous users
	Reason   string `json:"reason" binding:"required,min=5,max=200"`
	Duration int    `json:"duration"` // Ban duration in minutes (0 = permanent)
}

// WebSocket message types for real-time chat
type WebSocketChatMessage struct {
	Type string      `json:"type"` // "chat_message", "chat_delete", "user_join", "user_leave", "system_message"
	Data interface{} `json:"data"`
}

// Different WebSocket message data types
type WSChatMessageData struct {
	MessageID       string   `json:"message_id"`
	StreamID        string   `json:"stream_id"`
	Username        string   `json:"username"`
	Message         string   `json:"message"`
	ChatType        string   `json:"chat_type"`
	Timestamp       int64    `json:"timestamp"`
	UserID          *string  `json:"user_id,omitempty"`
	Amount          *float64 `json:"amount,omitempty"`
	HighlightColor  *string  `json:"highlight_color,omitempty"`
	DisplayDuration *int     `json:"display_duration,omitempty"`
}

type WSChatDeleteData struct {
	MessageID string `json:"message_id"`
	StreamID  string `json:"stream_id"`
	Reason    string `json:"reason,omitempty"`
}

type WSUserJoinLeaveData struct {
	StreamID  string  `json:"stream_id"`
	Username  string  `json:"username"`
	UserID    *string `json:"user_id,omitempty"`
	Timestamp int64   `json:"timestamp"`
}

type WSSystemMessageData struct {
	StreamID  string `json:"stream_id"`
	Message   string `json:"message"`
	Type      string `json:"type"` // "info", "warning", "error"
	Timestamp int64  `json:"timestamp"`
}
