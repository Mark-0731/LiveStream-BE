package request

// CreateStreamRequest for creating a new stream
type CreateStreamRequest struct {
	Title       string `json:"title" binding:"required,min=3,max=100"`
	Description string `json:"description" binding:"max=500"`
}
