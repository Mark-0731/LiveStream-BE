package services

import (
	"context"
	"errors"
	"fmt"
	"live-be/config"
	"live-be/models"
	"live-be/request"
	"live-be/response"
	"live-be/utils"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ChatService struct {
	chatCollection   *mongo.Collection
	streamCollection *mongo.Collection
	userCollection   *mongo.Collection
}

func NewChatService() *ChatService {
	return &ChatService{
		chatCollection:   config.DB.Collection("chats"),
		streamCollection: config.DB.Collection("streams"),
		userCollection:   config.DB.Collection("users"),
	}
}

// SendChatMessage sends a regular chat message to a stream
func (cs *ChatService) SendChatMessage(req *request.SendChatMessageRequest, userID *string, userRole *string) (*models.Chat, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Convert stream ID
	streamObjID, err := primitive.ObjectIDFromHex(req.StreamID)
	if err != nil {
		return nil, errors.New("invalid stream ID")
	}

	// Verify stream exists and is live
	var stream models.Stream
	err = cs.streamCollection.FindOne(ctx, bson.M{"_id": streamObjID}).Decode(&stream)
	if err != nil {
		return nil, errors.New("stream not found")
	}

	if stream.Status != models.StreamStatusLive {
		return nil, errors.New("stream is not live")
	}

	// Sanitize message content
	sanitizedMessage := utils.Security.SanitizeInput(req.Message)
	if sanitizedMessage == "" {
		return nil, errors.New("message cannot be empty after sanitization")
	}

	// Create chat message
	now := time.Now()
	chat := &models.Chat{
		ID:         primitive.NewObjectID(),
		StreamID:   streamObjID,
		StreamerID: stream.StreamerID,
		Username:   req.Username,
		Message:    sanitizedMessage,
		ChatType:   models.ChatTypeRegular,
		Status:     models.ChatStatusActive,
		IsDeleted:  false,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	// Set user ID if provided (authenticated user)
	if userID != nil {
		userObjID, err := primitive.ObjectIDFromHex(*userID)
		if err == nil {
			chat.UserID = &userObjID
		}
	}

	// Insert chat message
	_, err = cs.chatCollection.InsertOne(ctx, chat)
	if err != nil {
		return nil, fmt.Errorf("failed to save chat message: %v", err)
	}

	// Broadcast message via WebSocket asynchronously for better performance
	go func(chatMsg *models.Chat) {
		wsService := GetWebSocketService()
		wsService.BroadcastChatMessage(chatMsg)
		log.Printf("Chat message broadcasted: %s in stream %s", chatMsg.ID.Hex(), req.StreamID)
	}(chat)

	log.Printf("Chat message sent: %s in stream %s", chat.ID.Hex(), req.StreamID)
	return chat, nil
}

// CreateSuperChatMessage creates a chat message from a completed super chat
func (cs *ChatService) CreateSuperChatMessage(superChat *models.SuperChat) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Create chat message for the super chat
	now := time.Now()
	highlightColor := utils.SuperChat.GetHighlightColor(superChat.Amount)
	displayDuration := utils.SuperChat.GetDisplayDuration(superChat.Amount)

	chat := &models.Chat{
		ID:              primitive.NewObjectID(),
		StreamID:        superChat.StreamID,
		StreamerID:      superChat.StreamerID,
		Username:        superChat.ViewerName,
		Message:         superChat.Message,
		ChatType:        models.ChatTypeSuperChat,
		SuperChatID:     &superChat.ID,
		Amount:          &superChat.Amount,
		HighlightColor:  &highlightColor,
		DisplayDuration: &displayDuration,
		Status:          models.ChatStatusActive,
		IsDeleted:       false,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	// Insert chat message
	_, err := cs.chatCollection.InsertOne(ctx, chat)
	if err != nil {
		return fmt.Errorf("failed to create super chat message: %v", err)
	}

	// Broadcast message via WebSocket (SuperChat service will handle this)
	log.Printf("Super chat message created: %s for super chat %s", chat.ID.Hex(), superChat.ID.Hex())
	return nil
}

// GetChatHistory retrieves chat history for a stream with pagination
func (cs *ChatService) GetChatHistory(streamID string, page, limit int, before, after string) (*response.ChatHistoryResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	streamObjID, err := primitive.ObjectIDFromHex(streamID)
	if err != nil {
		return nil, errors.New("invalid stream ID")
	}

	// Build filter
	filter := bson.M{
		"stream_id":  streamObjID,
		"status":     models.ChatStatusActive,
		"is_deleted": false,
	}

	// Handle pagination with before/after cursors
	if before != "" {
		beforeObjID, err := primitive.ObjectIDFromHex(before)
		if err == nil {
			filter["_id"] = bson.M{"$lt": beforeObjID}
		}
	}
	if after != "" {
		afterObjID, err := primitive.ObjectIDFromHex(after)
		if err == nil {
			filter["_id"] = bson.M{"$gt": afterObjID}
		}
	}

	// Set default pagination
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	// Calculate skip value before goroutines
	skip := (page - 1) * limit

	// Use goroutines to fetch count and messages concurrently for better performance
	type result struct {
		total int64
		chats []models.Chat
		err   error
	}

	countChan := make(chan result, 1)
	messagesChan := make(chan result, 1)

	// Goroutine 1: Count total documents
	go func() {
		total, err := cs.chatCollection.CountDocuments(ctx, filter)
		countChan <- result{total: total, err: err}
	}()

	// Goroutine 2: Get messages
	go func() {
		opts := options.Find().
			SetSort(bson.D{{Key: "created_at", Value: -1}}). // Most recent first
			SetSkip(int64(skip)).
			SetLimit(int64(limit))

		cursor, err := cs.chatCollection.Find(ctx, filter, opts)
		if err != nil {
			messagesChan <- result{err: err}
			return
		}
		defer cursor.Close(ctx)

		var chats []models.Chat
		if err = cursor.All(ctx, &chats); err != nil {
			messagesChan <- result{err: err}
			return
		}
		messagesChan <- result{chats: chats, err: nil}
	}()

	// Wait for both operations to complete
	countResult := <-countChan
	if countResult.err != nil {
		return nil, countResult.err
	}
	total := countResult.total

	messagesResult := <-messagesChan
	if messagesResult.err != nil {
		return nil, messagesResult.err
	}
	chats := messagesResult.chats

	// Convert to response format
	messages := make([]response.ChatMessageResponse, len(chats))
	for i, chat := range chats {
		messages[i] = response.ChatMessageResponse{
			ID:              chat.ID.Hex(),
			StreamID:        chat.StreamID.Hex(),
			Username:        chat.Username,
			Message:         chat.Message,
			ChatType:        string(chat.ChatType),
			Timestamp:       chat.CreatedAt,
			IsDeleted:       chat.IsDeleted,
			Amount:          chat.Amount,
			HighlightColor:  chat.HighlightColor,
			DisplayDuration: chat.DisplayDuration,
		}
		if chat.UserID != nil {
			userID := chat.UserID.Hex()
			messages[i].UserID = &userID
		}
	}

	// Determine oldest and newest IDs for cursor pagination
	var oldestID, newestID *string
	if len(messages) > 0 {
		oldest := messages[len(messages)-1].ID
		newest := messages[0].ID
		oldestID = &oldest
		newestID = &newest
	}

	return &response.ChatHistoryResponse{
		Messages: messages,
		Total:    total,
		Page:     page,
		Limit:    limit,
		HasMore:  int64(skip+limit) < total,
		OldestID: oldestID,
		NewestID: newestID,
	}, nil
}

// DeleteChatMessage deletes a chat message (moderation)
func (cs *ChatService) DeleteChatMessage(messageID string, userID primitive.ObjectID, userRole models.UserRole, reason string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	messageObjID, err := primitive.ObjectIDFromHex(messageID)
	if err != nil {
		return errors.New("invalid message ID")
	}

	// Find the message
	var chat models.Chat
	err = cs.chatCollection.FindOne(ctx, bson.M{"_id": messageObjID}).Decode(&chat)
	if err != nil {
		return errors.New("message not found")
	}

	// Check permissions
	if !chat.CanDelete(userID, userRole) {
		return errors.New("insufficient permissions to delete this message")
	}

	// Update message as deleted
	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"is_deleted":    true,
			"status":        models.ChatStatusDeleted,
			"deleted_by":    userID,
			"deleted_at":    now,
			"delete_reason": reason,
			"updated_at":    now,
		},
	}

	_, err = cs.chatCollection.UpdateOne(ctx, bson.M{"_id": messageObjID}, update)
	if err != nil {
		return fmt.Errorf("failed to delete message: %v", err)
	}

	// Broadcast deletion via WebSocket
	wsService := GetWebSocketService()
	wsService.BroadcastChatDelete(messageID, chat.StreamID.Hex(), reason)

	log.Printf("Chat message deleted: %s by user %s", messageID, userID.Hex())
	return nil
}

// GetChatStats gets chat statistics for a stream
func (cs *ChatService) GetChatStats(streamID string, timeFrame int) (*response.ChatStatsResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	streamObjID, err := primitive.ObjectIDFromHex(streamID)
	if err != nil {
		return nil, errors.New("invalid stream ID")
	}

	// Build time filter (last N minutes)
	timeFilter := bson.M{"stream_id": streamObjID}
	if timeFrame > 0 {
		cutoff := time.Now().Add(-time.Duration(timeFrame) * time.Minute)
		timeFilter["created_at"] = bson.M{"$gte": cutoff}
	}

	// Aggregation pipeline for statistics
	pipeline := []bson.M{
		{"$match": timeFilter},
		{"$facet": bson.M{
			"stats": []bson.M{
				{"$group": bson.M{
					"_id":                    nil,
					"total_messages":         bson.M{"$sum": 1},
					"regular_messages":       bson.M{"$sum": bson.M{"$cond": []interface{}{bson.M{"$eq": []string{"$chat_type", "regular"}}, 1, 0}}},
					"superchat_messages":     bson.M{"$sum": bson.M{"$cond": []interface{}{bson.M{"$eq": []string{"$chat_type", "superchat"}}, 1, 0}}},
					"system_messages":        bson.M{"$sum": bson.M{"$cond": []interface{}{bson.M{"$eq": []string{"$chat_type", "system"}}, 1, 0}}},
					"deleted_messages":       bson.M{"$sum": bson.M{"$cond": []interface{}{"$is_deleted", 1, 0}}},
					"total_superchat_amount": bson.M{"$sum": bson.M{"$cond": []interface{}{bson.M{"$eq": []string{"$chat_type", "superchat"}}, bson.M{"$ifNull": []interface{}{"$amount", 0}}, 0}}},
				}},
			},
			"users": []bson.M{
				{"$match": bson.M{"user_id": bson.M{"$ne": nil}}},
				{"$group": bson.M{"_id": "$user_id"}},
				{"$count": "active_users"},
			},
		}},
	}

	cursor, err := cs.chatCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result struct {
		Stats []struct {
			TotalMessages        int64   `bson:"total_messages"`
			RegularMessages      int64   `bson:"regular_messages"`
			SuperChatMessages    int64   `bson:"superchat_messages"`
			SystemMessages       int64   `bson:"system_messages"`
			DeletedMessages      int64   `bson:"deleted_messages"`
			TotalSuperChatAmount float64 `bson:"total_superchat_amount"`
		} `bson:"stats"`
		Users []struct {
			ActiveUsers int64 `bson:"active_users"`
		} `bson:"users"`
	}

	if cursor.Next(ctx) {
		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}
	}

	stats := &response.ChatStatsResponse{
		StreamID: streamID,
	}

	if len(result.Stats) > 0 {
		s := result.Stats[0]
		stats.TotalMessages = s.TotalMessages
		stats.RegularMessages = s.RegularMessages
		stats.SuperChatMessages = s.SuperChatMessages
		stats.SystemMessages = s.SystemMessages
		stats.DeletedMessages = s.DeletedMessages
		stats.TotalSuperChatAmount = s.TotalSuperChatAmount

		// Calculate messages per minute
		if timeFrame > 0 && s.TotalMessages > 0 {
			stats.AverageMessagesPerMinute = float64(s.TotalMessages) / float64(timeFrame)
		}
	}

	if len(result.Users) > 0 {
		stats.ActiveUsers = result.Users[0].ActiveUsers
	}

	return stats, nil
}

// SendSystemMessage sends a system message to the chat
func (cs *ChatService) SendSystemMessage(streamID, message, messageType string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	streamObjID, err := primitive.ObjectIDFromHex(streamID)
	if err != nil {
		return errors.New("invalid stream ID")
	}

	// Get stream info
	var stream models.Stream
	err = cs.streamCollection.FindOne(ctx, bson.M{"_id": streamObjID}).Decode(&stream)
	if err != nil {
		return errors.New("stream not found")
	}

	// Create system message
	now := time.Now()
	chat := &models.Chat{
		ID:         primitive.NewObjectID(),
		StreamID:   streamObjID,
		StreamerID: stream.StreamerID,
		Username:   "System",
		Message:    message,
		ChatType:   models.ChatTypeSystem,
		Status:     models.ChatStatusActive,
		IsDeleted:  false,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	// Insert system message
	_, err = cs.chatCollection.InsertOne(ctx, chat)
	if err != nil {
		return fmt.Errorf("failed to save system message: %v", err)
	}

	// Broadcast via WebSocket
	wsService := GetWebSocketService()
	wsService.BroadcastSystemMessage(streamID, message, messageType)

	return nil
}
