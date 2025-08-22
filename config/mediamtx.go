package config

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// MediaMTXClient handles HTTP communication with MediaMTX server
type MediaMTXClient struct {
	ServerURL  string
	APIPort    string
	RTMPPort   string
	RTSPPort   string
	HLSPort    string
	WebRTCPort string
	httpClient *http.Client
	baseURL    string
}

// StreamPath represents a MediaMTX stream path
type StreamPath struct {
	Name        string `json:"name"`
	Source      string `json:"source,omitempty"`
	SourceReady bool   `json:"sourceReady"`
	Tracks      []any  `json:"tracks,omitempty"`
	Readers     int    `json:"readers"`
}

// StreamPathsResponse represents the response from MediaMTX paths API
type StreamPathsResponse struct {
	Items map[string]StreamPath `json:"items"`
}

var MediaMTX *MediaMTXClient

// InitMediaMTX initializes MediaMTX HTTP client
func InitMediaMTX() {
	MediaMTX = &MediaMTXClient{
		ServerURL:  AppConfig.MediaMTXServerURL,
		APIPort:    AppConfig.MediaMTXAPIPort,
		RTMPPort:   AppConfig.MediaMTXRTMPPort,
		RTSPPort:   AppConfig.MediaMTXRTSPPort,
		HLSPort:    AppConfig.MediaMTXHLSPort,
		WebRTCPort: AppConfig.MediaMTXWebRTCPort,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}

	MediaMTX.baseURL = fmt.Sprintf("http://%s:%s", MediaMTX.ServerURL, MediaMTX.APIPort)
	log.Printf("MediaMTX HTTP client initialized - API: %s", MediaMTX.baseURL)
}

// Simple HTTP request helper
func (m *MediaMTXClient) makeRequest(method, endpoint string) ([]byte, error) {
	url := fmt.Sprintf("%s%s", m.baseURL, endpoint)

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// GetStreamPaths gets all active stream paths via HTTP
func (m *MediaMTXClient) GetStreamPaths() (*StreamPathsResponse, error) {
	body, err := m.makeRequest("GET", "/v3/paths/list")
	if err != nil {
		return nil, err
	}

	var pathsResponse StreamPathsResponse
	if err := json.Unmarshal(body, &pathsResponse); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return &pathsResponse, nil
}

// GetStreamPath gets information about a specific stream path
func (m *MediaMTXClient) GetStreamPath(streamKey string) (*StreamPath, error) {
	paths, err := m.GetStreamPaths()
	if err != nil {
		return nil, err
	}

	if path, exists := paths.Items[streamKey]; exists {
		return &path, nil
	}

	return nil, fmt.Errorf("stream path not found: %s", streamKey)
}

// IsStreamLive checks if a stream is currently live via HTTP
func (m *MediaMTXClient) IsStreamLive(streamKey string) (bool, error) {
	path, err := m.GetStreamPath(streamKey)
	if err != nil {
		return false, err
	}

	return path.SourceReady, nil
}

// GetViewerCount gets the number of viewers for a stream via HTTP
func (m *MediaMTXClient) GetViewerCount(streamKey string) (int, error) {
	path, err := m.GetStreamPath(streamKey)
	if err != nil {
		return 0, err
	}

	return path.Readers, nil
}

// GenerateStreamingURLs generates all streaming URLs for a stream
func (m *MediaMTXClient) GenerateStreamingURLs(streamKey string) map[string]string {
	return map[string]string{
		"rtmp_publish": fmt.Sprintf("rtmp://%s:%s/%s", m.ServerURL, m.RTMPPort, streamKey),
		"rtmp_play":    fmt.Sprintf("rtmp://%s:%s/%s", m.ServerURL, m.RTMPPort, streamKey),
		"rtsp_play":    fmt.Sprintf("rtsp://%s:%s/%s", m.ServerURL, m.RTSPPort, streamKey),
		"hls_play":     fmt.Sprintf("http://%s:%s/%s/index.m3u8", m.ServerURL, m.HLSPort, streamKey),
		"webrtc_play":  fmt.Sprintf("http://%s:%s/%s", m.ServerURL, m.WebRTCPort, streamKey),
	}
}

// HealthCheck checks if MediaMTX server is running via HTTP
func (m *MediaMTXClient) HealthCheck() error {
	_, err := m.makeRequest("GET", "/v3/config/global/get")
	if err != nil {
		return fmt.Errorf("MediaMTX server is not reachable: %v", err)
	}
	return nil
}
