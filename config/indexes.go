package config

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CreateIndexes creates necessary database indexes for optimal performance and data integrity
func CreateIndexes() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 🚀 CRITICAL: Partial unique index to prevent concurrent live streams
	// This prevents race conditions when multiple tabs try to start stream simultaneously
	streamsCollection := DB.Collection("streams")

	// Create partial unique index: only one live stream per streamer
	liveStreamIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "streamer_id", Value: 1},
			{Key: "is_live", Value: 1},
		},
		Options: options.Index().
			SetUnique(true).
			SetPartialFilterExpression(bson.D{{Key: "is_live", Value: true}}).
			SetName("unique_live_stream_per_streamer"),
	}

	// Performance indexes for streams
	streamerStreamsIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "streamer_id", Value: 1},
			{Key: "created_at", Value: -1},
		},
		Options: options.Index().SetName("streamer_streams_sorted"),
	}

	liveStreamsIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "is_live", Value: 1},
			{Key: "viewer_count", Value: -1},
		},
		Options: options.Index().SetName("live_streams_by_viewers"),
	}

	streamStatusIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "status", Value: 1}},
		Options: options.Index().SetName("stream_status"),
	}

	streamIndexes := []mongo.IndexModel{
		liveStreamIndex,
		streamerStreamsIndex,
		liveStreamsIndex,
		streamStatusIndex,
	}

	_, err := streamsCollection.Indexes().CreateMany(ctx, streamIndexes)
	if err != nil {
		log.Printf("Error creating stream indexes: %v", err)
		return err
	}

	// Payment collection indexes
	paymentsCollection := DB.Collection("payments")

	paymentIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "streamer_id", Value: 1},
				{Key: "created_at", Value: -1},
			},
			Options: options.Index().SetName("streamer_payments"),
		},
		{
			Keys: bson.D{
				{Key: "stream_id", Value: 1},
				{Key: "created_at", Value: -1},
			},
			Options: options.Index().SetName("stream_payments"),
		},
		{
			Keys: bson.D{
				{Key: "payer_id", Value: 1},
				{Key: "created_at", Value: -1},
			},
			Options: options.Index().SetName("user_payments"),
		},
		{
			Keys:    bson.D{{Key: "payment_id", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("unique_payment_id"),
		},
	}

	_, err = paymentsCollection.Indexes().CreateMany(ctx, paymentIndexes)
	if err != nil {
		log.Printf("Error creating payment indexes: %v", err)
		return err
	}

	// User collection indexes
	usersCollection := DB.Collection("users")

	userIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("unique_email"),
		},
		{
			Keys:    bson.D{{Key: "role", Value: 1}},
			Options: options.Index().SetName("user_role"),
		},
	}

	_, err = usersCollection.Indexes().CreateMany(ctx, userIndexes)
	if err != nil {
		log.Printf("Error creating user indexes: %v", err)
		return err
	}

	// SuperChat collection indexes
	superChatsCollection := DB.Collection("superchats")

	superChatIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "stream_id", Value: 1},
				{Key: "created_at", Value: -1},
			},
			Options: options.Index().SetName("stream_superchats"),
		},
		{
			Keys: bson.D{
				{Key: "streamer_id", Value: 1},
				{Key: "created_at", Value: -1},
			},
			Options: options.Index().SetName("streamer_superchats"),
		},
		{
			Keys:    bson.D{{Key: "payment_id", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("unique_superchat_payment"),
		},
		{
			Keys: bson.D{
				{Key: "payment_status", Value: 1},
				{Key: "created_at", Value: -1},
			},
			Options: options.Index().SetName("superchat_status"),
		},
	}

	_, err = superChatsCollection.Indexes().CreateMany(ctx, superChatIndexes)
	if err != nil {
		log.Printf("Error creating superchat indexes: %v", err)
		return err
	}

	// Transaction collection indexes
	transactionsCollection := DB.Collection("transactions")

	transactionIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "created_at", Value: -1},
			},
			Options: options.Index().SetName("user_transactions"),
		},
		{
			Keys:    bson.D{{Key: "payment_id", Value: 1}},
			Options: options.Index().SetName("payment_transactions"),
		},
	}

	_, err = transactionsCollection.Indexes().CreateMany(ctx, transactionIndexes)
	if err != nil {
		log.Printf("Error creating transaction indexes: %v", err)
		return err
	}

	log.Println("✅ All database indexes created successfully")
	return nil
}
