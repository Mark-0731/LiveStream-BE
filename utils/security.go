package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
)

// SecurityUtils provides security-related utilities
type SecurityUtils struct{}

// GenerateSecureKey generates a cryptographically secure random key
func (su *SecurityUtils) GenerateSecureKey(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate secure key: %v", err)
	}
	return hex.EncodeToString(bytes), nil
}

// SanitizeInput sanitizes user input to prevent injection attacks
func (su *SecurityUtils) SanitizeInput(input string) string {
	// Remove potentially dangerous characters
	input = strings.ReplaceAll(input, "<", "&lt;")
	input = strings.ReplaceAll(input, ">", "&gt;")
	input = strings.ReplaceAll(input, "\"", "&quot;")
	input = strings.ReplaceAll(input, "'", "&#x27;")
	input = strings.ReplaceAll(input, "&", "&amp;")
	return strings.TrimSpace(input)
}

// ValidateStreamKey validates stream key format
func (su *SecurityUtils) ValidateStreamKey(key string) bool {
	// Stream key should be at least 32 characters and contain only alphanumeric characters and underscores
	if len(key) < 32 {
		return false
	}

	for _, char := range key {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '_') {
			return false
		}
	}
	return true
}

// Global instance for easy access
var Security = &SecurityUtils{}
