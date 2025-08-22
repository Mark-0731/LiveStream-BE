package response

import "live-be/models"

// StreamCreationResponse for stream creation with URLs
type StreamCreationResponse struct {
	Stream        models.Stream  `json:"stream"`
	StreamingURLs *StreamingURLs `json:"streaming_urls"`
	Message       string         `json:"message"`
}
