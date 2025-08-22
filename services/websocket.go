package services

import (
	"live-be/models"
	"live-be/request"
	"live-be/utils"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Allow connections from any origin in development
		// In production, you should check the origin properly
		return true
	},
}

type WebSocketService struct {
	// Map of stream ID to list of connected clients
	streamClients map[string][]*websocket.Conn
	mutex         sync.RWMutex
}

var wsService *WebSocketService
var wsOnce sync.Once

func GetWebSocketService() *WebSocketService {
	wsOnce.Do(func() {
		wsService = &WebSocketService{
			streamClients: make(map[string][]*websocket.Conn),
		}
	})
	return wsService
}

// WebSocket message types
type WSMessage struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type SuperChatWSData struct {
	SuperChatID     string  `json:"superchat_id"`
	StreamID        string  `json:"stream_id"`
	ViewerName      string  `json:"viewer_name"`
	Message         string  `json:"message"`
	Amount          float64 `json:"amount"`
	HighlightColor  string  `json:"highlight_color"`
	DisplayDuration int     `json:"display_duration"`
	Timestamp       int64   `json:"timestamp"`
}

// Chat WebSocket data structures
type ChatWSData struct {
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

type ChatDeleteWSData struct {
	MessageID string `json:"message_id"`
	StreamID  string `json:"stream_id"`
	Reason    string `json:"reason,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

type SystemMessageWSData struct {
	StreamID  string `json:"stream_id"`
	Message   string `json:"message"`
	Type      string `json:"type"` // "info", "warning", "error"
	Timestamp int64  `json:"timestamp"`
}

// HandleWebSocket handles WebSocket connections for a specific stream
func (ws *WebSocketService) HandleWebSocket(c *gin.Context) {
	streamID := c.Param("stream_id")
	if streamID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stream ID is required"})
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Failed to upgrade to WebSocket: %v", err)
		return
	}
	defer conn.Close()

	// Add client to stream
	ws.addClient(streamID, conn)
	defer ws.removeClient(streamID, conn)

	log.Printf("WebSocket client connected to stream: %s", streamID)

	// Send welcome message
	welcomeMsg := WSMessage{
		Type: "connected",
		Data: map[string]string{
			"stream_id": streamID,
			"message":   "Connected to stream",
		},
	}
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	conn.WriteJSON(welcomeMsg)

	// Set up ping/pong to keep connection alive with shorter timeouts
	conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		return nil
	})

	// Start a goroutine to send periodic pings
	pingDone := make(chan struct{})
	go func() {
		ticker := time.NewTicker(45 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					log.Printf("Failed to send ping: %v", err)
					return
				}
			case <-pingDone:
				return
			}
		}
	}()

	// Ensure ping goroutine stops when function exits
	defer close(pingDone)

	// Keep connection alive and handle messages
	for {
		// Read message from client (for ping/pong or other client messages)
		var msg WSMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket unexpected close error: %v", err)
			} else {
				log.Printf("WebSocket read error: %v", err)
			}
			break
		}

		// Reset read deadline on any message
		conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		conn.SetWriteDeadline(time.Now().Add(10 * time.Second))

		// Handle different message types from client
		switch msg.Type {
		case "ping":
			// Respond with pong
			pongMsg := WSMessage{
				Type: "pong",
				Data: map[string]string{"message": "pong"},
			}
			conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := conn.WriteJSON(pongMsg); err != nil {
				log.Printf("Failed to send pong: %v", err)
				break
			}
		case "chat_message":
			// Handle chat message from client
			if data, ok := msg.Data.(map[string]interface{}); ok {
				username, _ := data["username"].(string)
				message, _ := data["message"].(string)

				if username != "" && message != "" {
					// Save message to database using chat service
					chatService := NewChatService()
					chatReq := &request.SendChatMessageRequest{
						StreamID: streamID,
						Username: username,
						Message:  message,
					}

					// Save to database (this will also broadcast via WebSocket)
					_, err := chatService.SendChatMessage(chatReq, nil, nil)
					if err != nil {
						// If database save fails, still broadcast the message
						chatData := ChatWSData{
							MessageID: utils.GenerateRequestID(),
							StreamID:  streamID,
							Username:  username,
							Message:   message,
							ChatType:  "regular",
							Timestamp: time.Now().Unix(),
						}

						broadcastMsg := WSMessage{
							Type: "chat_message",
							Data: chatData,
						}

						ws.broadcastToStream(streamID, broadcastMsg)
					}
				}
			}
		default:
			// Unknown message type
		}
	}
}

// BroadcastSuperChat broadcasts a super chat to all connected clients of a stream
func (ws *WebSocketService) BroadcastSuperChat(superChat *models.SuperChat) {
	ws.mutex.RLock()
	clients, exists := ws.streamClients[superChat.StreamID.Hex()]
	ws.mutex.RUnlock()

	if !exists || len(clients) == 0 {
		log.Printf("No WebSocket clients connected to stream: %s", superChat.StreamID.Hex())
		return
	}

	// Prepare super chat data for broadcast
	superChatData := SuperChatWSData{
		SuperChatID:     superChat.ID.Hex(),
		StreamID:        superChat.StreamID.Hex(),
		ViewerName:      superChat.ViewerName,
		Message:         superChat.Message,
		Amount:          superChat.Amount,
		HighlightColor:  utils.SuperChat.GetHighlightColor(superChat.Amount),
		DisplayDuration: utils.SuperChat.GetDisplayDuration(superChat.Amount),
		Timestamp:       superChat.CreatedAt.Unix(),
	}

	message := WSMessage{
		Type: "superchat",
		Data: superChatData,
	}

	// Broadcast to all clients
	ws.mutex.Lock()
	var activeClients []*websocket.Conn
	for _, client := range clients {
		client.SetWriteDeadline(time.Now().Add(5 * time.Second))
		err := client.WriteJSON(message)
		if err != nil {
			log.Printf("Failed to send super chat to client: %v", err)
			client.Close()
		} else {
			activeClients = append(activeClients, client)
		}
	}
	// Update the client list to remove disconnected clients
	ws.streamClients[superChat.StreamID.Hex()] = activeClients
	ws.mutex.Unlock()

	log.Printf("Broadcasted super chat to %d clients for stream: %s", len(activeClients), superChat.StreamID.Hex())
}

// BroadcastViewerCount broadcasts viewer count updates
func (ws *WebSocketService) BroadcastViewerCount(streamID string, viewerCount int) {
	ws.mutex.RLock()
	clients, exists := ws.streamClients[streamID]
	ws.mutex.RUnlock()

	if !exists || len(clients) == 0 {
		return
	}

	message := WSMessage{
		Type: "viewer_count",
		Data: map[string]any{
			"stream_id":    streamID,
			"viewer_count": viewerCount,
		},
	}

	// Broadcast to all clients
	ws.mutex.Lock()
	var activeClients []*websocket.Conn
	for _, client := range clients {
		client.SetWriteDeadline(time.Now().Add(5 * time.Second))
		err := client.WriteJSON(message)
		if err != nil {
			log.Printf("Failed to send viewer count to client: %v", err)
			client.Close()
		} else {
			activeClients = append(activeClients, client)
		}
	}
	ws.streamClients[streamID] = activeClients
	ws.mutex.Unlock()
}

// BroadcastStreamStatus broadcasts stream status changes (live, ended, etc.)
func (ws *WebSocketService) BroadcastStreamStatus(streamID, status string) {
	ws.mutex.RLock()
	clients, exists := ws.streamClients[streamID]
	ws.mutex.RUnlock()

	if !exists || len(clients) == 0 {
		return
	}

	message := WSMessage{
		Type: "stream_status",
		Data: map[string]any{
			"stream_id": streamID,
			"status":    status,
		},
	}

	// Broadcast to all clients
	ws.mutex.Lock()
	var activeClients []*websocket.Conn
	for _, client := range clients {
		client.SetWriteDeadline(time.Now().Add(5 * time.Second))
		err := client.WriteJSON(message)
		if err != nil {
			log.Printf("Failed to send stream status to client: %v", err)
			client.Close()
		} else {
			activeClients = append(activeClients, client)
		}
	}
	ws.streamClients[streamID] = activeClients
	ws.mutex.Unlock()
}

// addClient adds a WebSocket client to a stream
func (ws *WebSocketService) addClient(streamID string, conn *websocket.Conn) {
	ws.mutex.Lock()
	defer ws.mutex.Unlock()

	if ws.streamClients[streamID] == nil {
		ws.streamClients[streamID] = make([]*websocket.Conn, 0)
	}
	ws.streamClients[streamID] = append(ws.streamClients[streamID], conn)
}

// removeClient removes a WebSocket client from a stream
func (ws *WebSocketService) removeClient(streamID string, conn *websocket.Conn) {
	ws.mutex.Lock()
	defer ws.mutex.Unlock()

	clients := ws.streamClients[streamID]
	for i, client := range clients {
		if client == conn {
			// Remove client from slice
			ws.streamClients[streamID] = append(clients[:i], clients[i+1:]...)
			break
		}
	}

	// Clean up empty stream entries
	if len(ws.streamClients[streamID]) == 0 {
		delete(ws.streamClients, streamID)
	}
}

// GetConnectedClients returns the number of connected clients for a stream
func (ws *WebSocketService) GetConnectedClients(streamID string) int {
	ws.mutex.RLock()
	defer ws.mutex.RUnlock()

	clients, exists := ws.streamClients[streamID]
	if !exists {
		return 0
	}
	return len(clients)
}

// BroadcastChatMessage broadcasts a regular chat message to all connected clients
func (ws *WebSocketService) BroadcastChatMessage(chat *models.Chat) {
	ws.mutex.RLock()
	clients, exists := ws.streamClients[chat.StreamID.Hex()]
	ws.mutex.RUnlock()

	if !exists || len(clients) == 0 {
		log.Printf("No WebSocket clients connected to stream: %s", chat.StreamID.Hex())
		return
	}

	// Prepare chat data for broadcast
	chatData := ChatWSData{
		MessageID: chat.ID.Hex(),
		StreamID:  chat.StreamID.Hex(),
		Username:  chat.Username,
		Message:   chat.Message,
		ChatType:  string(chat.ChatType),
		Timestamp: chat.CreatedAt.Unix(),
	}

	// Add user ID if available
	if chat.UserID != nil {
		userID := chat.UserID.Hex()
		chatData.UserID = &userID
	}

	// Add super chat fields if applicable
	if chat.IsSuperChat() {
		chatData.Amount = chat.Amount
		chatData.HighlightColor = chat.HighlightColor
		chatData.DisplayDuration = chat.DisplayDuration
	}

	message := WSMessage{
		Type: "chat_message",
		Data: chatData,
	}

	// Broadcast to all clients
	ws.mutex.Lock()
	var activeClients []*websocket.Conn
	for _, client := range clients {
		client.SetWriteDeadline(time.Now().Add(5 * time.Second))
		err := client.WriteJSON(message)
		if err != nil {
			log.Printf("Failed to send chat message to client: %v", err)
			client.Close()
		} else {
			activeClients = append(activeClients, client)
		}
	}
	ws.streamClients[chat.StreamID.Hex()] = activeClients
	ws.mutex.Unlock()

	log.Printf("Broadcasted chat message to %d clients for stream: %s", len(activeClients), chat.StreamID.Hex())
}

// BroadcastChatDelete broadcasts a chat message deletion to all connected clients
func (ws *WebSocketService) BroadcastChatDelete(messageID, streamID, reason string) {
	ws.mutex.RLock()
	clients, exists := ws.streamClients[streamID]
	ws.mutex.RUnlock()

	if !exists || len(clients) == 0 {
		return
	}

	deleteData := ChatDeleteWSData{
		MessageID: messageID,
		StreamID:  streamID,
		Reason:    reason,
		Timestamp: time.Now().Unix(),
	}

	message := WSMessage{
		Type: "chat_delete",
		Data: deleteData,
	}

	// Broadcast to all clients
	ws.mutex.Lock()
	var activeClients []*websocket.Conn
	for _, client := range clients {
		client.SetWriteDeadline(time.Now().Add(5 * time.Second))
		err := client.WriteJSON(message)
		if err != nil {
			log.Printf("Failed to send chat delete to client: %v", err)
			client.Close()
		} else {
			activeClients = append(activeClients, client)
		}
	}
	ws.streamClients[streamID] = activeClients
	ws.mutex.Unlock()
}

// BroadcastSystemMessage broadcasts a system message to all connected clients
func (ws *WebSocketService) BroadcastSystemMessage(streamID, message, messageType string) {
	ws.mutex.RLock()
	clients, exists := ws.streamClients[streamID]
	ws.mutex.RUnlock()

	if !exists || len(clients) == 0 {
		return
	}

	systemData := SystemMessageWSData{
		StreamID:  streamID,
		Message:   message,
		Type:      messageType,
		Timestamp: time.Now().Unix(),
	}

	wsMessage := WSMessage{
		Type: "system_message",
		Data: systemData,
	}

	// Broadcast to all clients
	ws.mutex.Lock()
	var activeClients []*websocket.Conn
	for _, client := range clients {
		client.SetWriteDeadline(time.Now().Add(5 * time.Second))
		err := client.WriteJSON(wsMessage)
		if err != nil {
			log.Printf("Failed to send system message to client: %v", err)
			client.Close()
		} else {
			activeClients = append(activeClients, client)
		}
	}
	ws.streamClients[streamID] = activeClients
	ws.mutex.Unlock()
}

// broadcastToStream broadcasts a message to all clients connected to a specific stream
func (ws *WebSocketService) broadcastToStream(streamID string, message WSMessage) {
	ws.mutex.RLock()
	clients, exists := ws.streamClients[streamID]
	ws.mutex.RUnlock()

	if !exists || len(clients) == 0 {
		return
	}

	// Broadcast to all clients with timeout
	ws.mutex.Lock()
	var activeClients []*websocket.Conn
	for _, client := range clients {
		// Set write deadline to prevent hanging
		client.SetWriteDeadline(time.Now().Add(5 * time.Second))
		err := client.WriteJSON(message)
		if err != nil {
			log.Printf("Failed to broadcast message to client: %v", err)
			client.Close()
		} else {
			activeClients = append(activeClients, client)
		}
	}
	ws.streamClients[streamID] = activeClients
	ws.mutex.Unlock()
}
