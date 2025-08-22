package utils

// SuperChatUtils provides shared utilities for super chat functionality
type SuperChatUtils struct{}

// GetHighlightColor returns color based on super chat amount
func (scu *SuperChatUtils) GetHighlightColor(amount float64) string {
	switch {
	case amount >= 500:
		return "#FF6B6B" // Red for high amounts
	case amount >= 200:
		return "#4ECDC4" // Teal for medium-high amounts
	case amount >= 100:
		return "#45B7D1" // Blue for medium amounts
	case amount >= 50:
		return "#96CEB4" // Green for low-medium amounts
	default:
		return "#FFEAA7" // Yellow for low amounts
	}
}

// GetDisplayDuration returns display duration based on super chat amount
func (scu *SuperChatUtils) GetDisplayDuration(amount float64) int {
	switch {
	case amount >= 500:
		return 30 // 30 seconds for high amounts
	case amount >= 200:
		return 20 // 20 seconds for medium-high amounts
	case amount >= 100:
		return 15 // 15 seconds for medium amounts
	case amount >= 50:
		return 10 // 10 seconds for low-medium amounts
	default:
		return 5 // 5 seconds for low amounts
	}
}

// Global instance for easy access
var SuperChat = &SuperChatUtils{}
