package services

import (
	"context"
	"errors"
	"fmt"
	"live-be/config"
	"live-be/models"
	"live-be/request"
	"live-be/utils"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type StreamService struct {
	streamCollection *mongo.Collection
	userCollection   *mongo.Collection
}

func NewStreamService() *StreamService {
	return &StreamService{
		streamCollection: config.DB.Collection("streams"),
		userCollection:   config.DB.Collection("users"),
	}
}

// GetLiveStreams gets all currently live streams - OPTIMIZED with aggregation and streamer info
func (ss *StreamService) GetLiveStreams() ([]models.Stream, error) {
	// 🚀 OPTIMIZED: Use context with timeout to prevent hanging queries
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 🚀 OPTIMIZED: Use aggregation to get streams with streamer info in single query
	// Show only live streams
	pipeline := []bson.M{
		{"$match": bson.M{"is_live": true}},
		{"$lookup": bson.M{
			"from":         "users",
			"localField":   "streamer_id",
			"foreignField": "_id",
			"as":           "streamer_info",
		}},
		{"$sort": bson.M{"viewer_count": -1}}, // Sort by viewer count desc
	}

	cursor, err := ss.streamCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []struct {
		models.Stream `bson:",inline"`
		StreamerInfo  []models.User `bson:"streamer_info"`
	}

	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	// Simple loop for processing results - populate streamer names
	streams := make([]models.Stream, len(results))
	for i, result := range results {
		streams[i] = result.Stream
		// 🚀 ENRICHED: Add streamer username for frontend convenience
		if len(result.StreamerInfo) > 0 {
			streams[i].StreamerName = result.StreamerInfo[0].Username
		}
	}

	return streams, nil
}

// GetStreamByID gets stream by ID
func (ss *StreamService) GetStreamByID(streamID string) (*models.Stream, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(streamID)
	if err != nil {
		return nil, errors.New("invalid stream ID")
	}

	var stream models.Stream
	err = ss.streamCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&stream)
	if err != nil {
		return nil, err
	}

	return &stream, nil
}

// GetStreamerStreams gets streams for a specific streamer with pagination
func (ss *StreamService) GetStreamerStreams(streamerID string, page, limit int) ([]models.Stream, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(streamerID)
	if err != nil {
		return nil, 0, errors.New("invalid streamer ID")
	}

	filter := bson.M{"streamer_id": objID}

	// Get total count
	total, err := ss.streamCollection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// 🚀 OPTIMIZED: Add pagination to prevent loading 100+ streams
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	skip := (page - 1) * limit
	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}). // Sort by creation date desc
		SetSkip(int64(skip)).
		SetLimit(int64(limit))

	cursor, err := ss.streamCollection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var streams []models.Stream
	if err = cursor.All(ctx, &streams); err != nil {
		return nil, 0, err
	}

	return streams, total, nil
}

// StartStream starts a stream (after payment verification) - OPTIMIZED with goroutines
func (ss *StreamService) StartStream(streamID, streamerID string) error {
	streamObjID, err := primitive.ObjectIDFromHex(streamID)
	if err != nil {
		return errors.New("invalid stream ID")
	}

	streamerObjID, err := primitive.ObjectIDFromHex(streamerID)
	if err != nil {
		return errors.New("invalid streamer ID")
	}

	// 🚀 OPTIMIZED: Use goroutines to verify stream and check live streams concurrently
	type streamResult struct {
		stream models.Stream
		err    error
	}

	type liveCountResult struct {
		count int64
		err   error
	}

	streamChan := make(chan streamResult, 1)
	liveCountChan := make(chan liveCountResult, 1)

	// Goroutine 1: Verify stream belongs to streamer (removed payment requirement for streamers who paid joining fee)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		var stream models.Stream
		err := ss.streamCollection.FindOne(ctx, bson.M{
			"_id":         streamObjID,
			"streamer_id": streamerObjID,
		}).Decode(&stream)
		streamChan <- streamResult{stream: stream, err: err}
	}()

	// Goroutine 2: Check if streamer already has OTHER live streams (exclude current stream)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		count, err := ss.streamCollection.CountDocuments(ctx, bson.M{
			"streamer_id": streamerObjID,
			"is_live":     true,
			"_id":         bson.M{"$ne": streamObjID}, // Exclude the current stream
		})
		liveCountChan <- liveCountResult{count: count, err: err}
	}()

	// Wait for both goroutines
	streamRes := <-streamChan
	liveCountRes := <-liveCountChan

	if streamRes.err != nil {
		return errors.New("stream not found")
	}

	// Check if streamer has paid joining fee
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var user models.User
	err = ss.userCollection.FindOne(ctx, bson.M{"_id": streamerObjID}).Decode(&user)
	if err != nil {
		return errors.New("streamer not found")
	}

	if !user.CanCreateStreams() {
		return errors.New("joining fee payment required")
	}

	if liveCountRes.err != nil {
		return liveCountRes.err
	}

	if liveCountRes.count > 0 {
		return errors.New("streamer already has a live stream")
	}

	// Get stream details for MediaMTX integration
	var stream models.Stream
	err = ss.streamCollection.FindOne(context.Background(), bson.M{"_id": streamObjID}).Decode(&stream)
	if err != nil {
		return errors.New("stream not found")
	}

	// Check if stream is actually live on MediaMTX
	isLive, err := config.MediaMTX.IsStreamLive(stream.StreamKey)
	if err != nil {
		log.Printf("Warning: Could not check MediaMTX stream status: %v", err)
	}

	// Start the stream with DB-level protection against concurrent live streams
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = ss.streamCollection.UpdateOne(
		ctx,
		bson.M{"_id": streamObjID},
		bson.M{
			"$set": bson.M{
				"is_live":      true,
				"status":       models.StreamStatusLive,
				"started_at":   time.Now(),
				"viewer_count": 0,
				"updated_at":   time.Now(),
			},
		},
	)

	// 🚀 CRITICAL: Handle duplicate key error (code 11000) from unique index
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return errors.New("streamer already has a live stream - prevented by database constraint")
		}
		return err
	}

	// Notify WebSocket clients about stream status change
	wsService := GetWebSocketService()
	wsService.BroadcastStreamStatus(streamObjID.Hex(), "live")

	log.Printf("Stream started successfully: %s (MediaMTX Live: %v)", stream.StreamKey, isLive)
	return nil
}

// StopStream stops a stream
func (ss *StreamService) StopStream(streamID, streamerID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	streamObjID, err := primitive.ObjectIDFromHex(streamID)
	if err != nil {
		return errors.New("invalid stream ID")
	}

	streamerObjID, err := primitive.ObjectIDFromHex(streamerID)
	if err != nil {
		return errors.New("invalid streamer ID")
	}

	// Verify stream belongs to streamer
	var stream models.Stream
	err = ss.streamCollection.FindOne(ctx, bson.M{
		"_id":         streamObjID,
		"streamer_id": streamerObjID,
		"is_live":     true,
	}).Decode(&stream)
	if err != nil {
		return errors.New("live stream not found")
	}

	// Stop the stream
	_, err = ss.streamCollection.UpdateOne(
		ctx,
		bson.M{"_id": streamObjID},
		bson.M{
			"$set": bson.M{
				"is_live":      false,
				"status":       models.StreamStatusEnded,
				"ended_at":     time.Now(),
				"viewer_count": 0,
				"updated_at":   time.Now(),
			},
		},
	)

	if err != nil {
		return err
	}

	// MediaMTX will automatically clean up when stream ends

	// Notify WebSocket clients about stream status change
	wsService := GetWebSocketService()
	wsService.BroadcastStreamStatus(streamObjID.Hex(), "ended")

	log.Printf("Stream stopped successfully: %s", stream.StreamKey)
	return nil
}

// UpdateViewerCount updates viewer count for a stream
func (ss *StreamService) UpdateViewerCount(streamID string, viewerCount int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(streamID)
	if err != nil {
		return errors.New("invalid stream ID")
	}

	// Get stream details
	var stream models.Stream
	err = ss.streamCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&stream)
	if err != nil {
		return errors.New("stream not found")
	}

	// Optionally sync with MediaMTX viewer count
	mediaMTXViewers, err := config.MediaMTX.GetViewerCount(stream.StreamKey)
	if err != nil {
		log.Printf("Warning: Could not get MediaMTX viewer count: %v", err)
	} else {
		// Use MediaMTX viewer count if it's higher (more accurate)
		if mediaMTXViewers > viewerCount {
			viewerCount = mediaMTXViewers
		}
	}

	_, err = ss.streamCollection.UpdateOne(
		ctx,
		bson.M{"_id": objID, "is_live": true},
		bson.M{
			"$set": bson.M{
				"viewer_count": viewerCount,
				"updated_at":   time.Now(),
			},
		},
	)

	if err != nil {
		return errors.New("failed to update viewer count or stream is not live")
	}

	// Broadcast viewer count update via WebSocket
	wsService := GetWebSocketService()
	wsService.BroadcastViewerCount(streamID, viewerCount)

	return nil
}

// Removed complex sync function - keeping it simple for frontend

// CreateStream creates a simple stream (no scheduling)
func (ss *StreamService) CreateStream(streamerID string, req *request.CreateStreamRequest) (*models.Stream, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	streamerObjID, err := primitive.ObjectIDFromHex(streamerID)
	if err != nil {
		return nil, errors.New("invalid streamer ID")
	}

	// Check if streamer has paid joining fee
	var user models.User
	err = ss.userCollection.FindOne(ctx, bson.M{"_id": streamerObjID}).Decode(&user)
	if err != nil {
		return nil, errors.New("streamer not found")
	}

	if !user.CanCreateStreams() {
		return nil, errors.New("joining fee payment required before creating streams")
	}

	// Generate secure stream key
	streamKey, err := generateSecureStreamKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate stream key: %v", err)
	}

	stream := &models.Stream{
		ID:          primitive.NewObjectID(),
		StreamerID:  streamerObjID,
		Title:       req.Title,
		Description: req.Description,
		StreamKey:   streamKey,
		Status:      models.StreamStatusEnded, // Created but not live yet
		IsLive:      false,
		ViewerCount: 0,
		TotalEarned: 0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err = ss.streamCollection.InsertOne(ctx, stream)
	if err != nil {
		return nil, err
	}

	return stream, nil
}

// Helper function to generate secure stream key
func generateSecureStreamKey() (string, error) {
	// Generate secure key using security utils
	key, err := utils.Security.GenerateSecureKey(32)
	if err != nil {
		return "", err
	}

	// Add prefix with timestamp
	return fmt.Sprintf("stream_%s_%d", key, time.Now().Unix()), nil
}
