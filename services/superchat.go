package services

import (
	"context"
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

type SuperChatService struct {
	collection       *mongo.Collection
	streamCollection *mongo.Collection
	userCollection   *mongo.Collection
	paymentService   *PaymentService
}

func NewSuperChatService() *SuperChatService {
	return &SuperChatService{
		collection:       config.DB.Collection("superchats"),
		streamCollection: config.DB.Collection("streams"),
		userCollection:   config.DB.Collection("users"),
		paymentService:   NewPaymentService(),
	}
}

// CreateSuperChatOrder creates a new super chat order with Razorpay
func (scs *SuperChatService) CreateSuperChatOrder(req *request.CreateSuperChatRequest) (*response.SuperChatOrderResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Convert stream ID to ObjectID
	streamObjID, err := primitive.ObjectIDFromHex(req.StreamID)
	if err != nil {
		return nil, fmt.Errorf("invalid stream ID: %v", err)
	}

	// Get stream details
	var stream models.Stream
	err = scs.streamCollection.FindOne(ctx, bson.M{"_id": streamObjID}).Decode(&stream)
	if err != nil {
		return nil, fmt.Errorf("stream not found: %v", err)
	}

	// Validate amount (minimum ₹10, maximum ₹10,000)
	if req.Amount < 10 || req.Amount > 10000 {
		return nil, fmt.Errorf("super chat amount must be between ₹10 and ₹10,000")
	}

	// Calculate revenue split using centralized utility
	revenueSplit := utils.Revenue.CalculateRevenueSplit(float64(req.Amount), models.PaymentTypeSuperChat)
	streamerShare := revenueSplit.StreamerEarning
	adminShare := revenueSplit.AdminEarning

	// Create Razorpay order
	amountInPaise := int(req.Amount * 100) // Convert to paise
	orderData := map[string]any{
		"amount":   amountInPaise,
		"currency": "INR",
		"receipt":  fmt.Sprintf("superchat_%s_%d", req.StreamID, time.Now().Unix()),
	}

	razorpayOrder, err := config.RazorpayClient.Order.Create(orderData, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create Razorpay order: %v", err)
	}

	// Create super chat record
	superChat := &models.SuperChat{
		ID:            primitive.NewObjectID(),
		StreamID:      streamObjID,
		StreamerID:    stream.StreamerID,
		ViewerName:    req.ViewerName,
		Message:       req.Message,
		Amount:        req.Amount,
		StreamerShare: streamerShare,
		AdminShare:    adminShare,
		PaymentID:     razorpayOrder["id"].(string),
		PaymentStatus: "pending",
		CreatedAt:     time.Now(),
	}

	// Insert super chat
	_, err = scs.collection.InsertOne(ctx, superChat)
	if err != nil {
		return nil, fmt.Errorf("failed to create super chat: %v", err)
	}

	// Prepare response
	response := &response.SuperChatOrderResponse{
		SuperChatID:     superChat.ID.Hex(),
		StreamID:        req.StreamID,
		StreamTitle:     stream.Title,
		ViewerName:      req.ViewerName,
		Message:         req.Message,
		Amount:          req.Amount,
		StreamerShare:   streamerShare,
		AdminShare:      adminShare,
		RazorpayOrderID: razorpayOrder["id"].(string),
		RazorpayKeyID:   config.AppConfig.RazorpayKeyID,
		Currency:        "INR",
		AmountInPaise:   amountInPaise,
		HighlightColor:  utils.SuperChat.GetHighlightColor(req.Amount),
		DisplayDuration: utils.SuperChat.GetDisplayDuration(req.Amount),
		CreatedAt:       superChat.CreatedAt,
	}

	return response, nil
}

// ProcessSuperChatPayment processes verified super chat payments (called from PaymentService)
func (scs *SuperChatService) ProcessSuperChatPayment(req *request.PaymentVerificationRequest, payment map[string]any) (*response.PaymentVerificationResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Find super chat by Razorpay order ID
	var superChat models.SuperChat
	err := scs.collection.FindOne(ctx, bson.M{"payment_id": req.OrderID}).Decode(&superChat)
	if err != nil {
		return &response.PaymentVerificationResponse{
			Success: false,
			Message: "Super chat order not found",
		}, nil
	}

	if superChat.PaymentStatus == "completed" {
		return &response.PaymentVerificationResponse{
			Success: false,
			Message: "Super chat already processed",
		}, nil
	}

	// Start MongoDB transaction for atomic operations
	session, err := scs.collection.Database().Client().StartSession()
	if err != nil {
		return nil, fmt.Errorf("failed to start MongoDB session: %v", err)
	}
	defer session.EndSession(ctx)

	var paymentRecord *models.Payment

	// Execute all operations in a MongoDB transaction
	err = mongo.WithSession(ctx, session, func(sc mongo.SessionContext) error {
		// Start transaction
		if err := session.StartTransaction(); err != nil {
			return fmt.Errorf("failed to start transaction: %v", err)
		}

		// Update super chat status
		_, err = scs.collection.UpdateOne(
			sc,
			bson.M{"_id": superChat.ID},
			bson.M{
				"$set": bson.M{
					"payment_status": "completed",
					"updated_at":     time.Now(),
				},
			},
		)
		if err != nil {
			session.AbortTransaction(sc)
			return fmt.Errorf("failed to update super chat status: %v", err)
		}

		// Create payment record for tracking
		amount := payment["amount"].(float64) / 100 // Convert from paise to rupees
		// Calculate revenue split using centralized utility
		revenueSplit := utils.Revenue.CalculateRevenueSplit(amount, models.PaymentTypeSuperChat)
		streamerEarning := revenueSplit.StreamerEarning
		adminEarning := revenueSplit.AdminEarning

		paymentRecord = &models.Payment{
			ID:              primitive.NewObjectID(),
			PaymentID:       req.PaymentID,
			OrderID:         req.OrderID,
			PaymentType:     models.PaymentTypeSuperChat,
			PayerName:       superChat.ViewerName,
			StreamID:        &superChat.StreamID,
			StreamerID:      superChat.StreamerID,
			Amount:          amount,
			StreamerEarning: streamerEarning,
			AdminEarning:    adminEarning,
			Message:         superChat.Message,
			Status:          models.PaymentStatusCompleted,
			RazorpayData: models.RazorpayData{
				PaymentID: req.PaymentID,
				OrderID:   req.OrderID,
				Signature: req.Signature,
				Method:    payment["method"].(string),
				Currency:  payment["currency"].(string),
				Amount:    int(payment["amount"].(float64)),
				Status:    payment["status"].(string),
				CreatedAt: int64(payment["created_at"].(float64)),
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Insert payment record
		_, err = scs.paymentService.paymentCollection.InsertOne(sc, paymentRecord)
		if err != nil {
			session.AbortTransaction(sc)
			return fmt.Errorf("failed to create payment record: %v", err)
		}

		// Update stream total earned
		_, err = scs.streamCollection.UpdateOne(
			sc,
			bson.M{"_id": superChat.StreamID},
			bson.M{"$inc": bson.M{"total_earned": streamerEarning}, "$set": bson.M{"updated_at": time.Now()}},
		)
		if err != nil {
			session.AbortTransaction(sc)
			return fmt.Errorf("failed to update stream: %v", err)
		}

		// Commit transaction
		if err := session.CommitTransaction(sc); err != nil {
			return fmt.Errorf("failed to commit transaction: %v", err)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("super chat payment processing failed: %v", err)
	}

	// Run post-processing tasks concurrently using goroutines for better performance
	superChat.PaymentStatus = "completed"
	wsService := GetWebSocketService()
	chatService := NewChatService()
	revenueService := NewRevenueService()

	// Channel to collect any errors from concurrent operations
	errorChan := make(chan error, 3)

	// Task 1: Distribute revenue (separate transaction)
	go func() {
		err := revenueService.DistributeRevenue(
			context.Background(),
			paymentRecord.ID,
			superChat.StreamerID,
			paymentRecord.Amount,
			fmt.Sprintf("Super Chat: %s", superChat.Message),
			models.PaymentTypeSuperChat,
		)
		if err != nil {
			log.Printf("Super chat payment verified but revenue distribution failed: %v", err)
		}
		errorChan <- err
	}()

	// Task 2: Broadcast super chat to WebSocket connections for real-time display
	go func() {
		wsService.BroadcastSuperChat(&superChat)
		log.Printf("Super chat broadcasted: %s", superChat.ID.Hex())
		errorChan <- nil // No error expected from broadcasting
	}()

	// Task 3: Create chat message for the super chat
	go func() {
		err := chatService.CreateSuperChatMessage(&superChat)
		if err != nil {
			log.Printf("Failed to create chat message for super chat %s: %v", superChat.ID.Hex(), err)
		}
		errorChan <- err
	}()

	// Wait for all goroutines to complete (with timeout)
	go func() {
		time.Sleep(5 * time.Second) // Timeout for goroutines
		errorChan <- fmt.Errorf("timeout waiting for concurrent operations")
	}()

	// Collect results from first 3 goroutines (ignore timeout goroutine)
	completedTasks := 0
	for completedTasks < 3 {
		select {
		case err := <-errorChan:
			if err != nil {
				log.Printf("Concurrent operation error: %v", err)
			}
			completedTasks++
		case <-time.After(10 * time.Second):
			log.Printf("Warning: Some concurrent operations are taking longer than expected")
			completedTasks = 3 // Break the loop
		}
	}

	// Get revenue description for success message
	finalRevenueSplit := utils.Revenue.CalculateRevenueSplit(paymentRecord.Amount, models.PaymentTypeSuperChat)
	revenueDescription := utils.Revenue.GetRevenueDescription(finalRevenueSplit)

	return &response.PaymentVerificationResponse{
		Success:   true,
		Message:   fmt.Sprintf("💰 Super chat verified! Revenue split: %s", revenueDescription),
		PaymentID: req.PaymentID,
		StreamID:  superChat.StreamID.Hex(),
	}, nil
}

// VerifyAndBroadcastSuperChat - DEPRECATED: Use ProcessSuperChatPayment instead
func (scs *SuperChatService) VerifyAndBroadcastSuperChat(razorpayOrderID, razorpayPaymentID string) (*models.SuperChat, error) {
	// This function is deprecated to avoid duplication
	// Use ProcessSuperChatPayment for payment verification
	return nil, fmt.Errorf("deprecated: use ProcessSuperChatPayment instead")
}

// GetStreamSuperChats gets super chats for a stream with pagination
func (scs *SuperChatService) GetStreamSuperChats(streamID string, page, limit int, status string) ([]models.SuperChat, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	streamObjID, err := primitive.ObjectIDFromHex(streamID)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid stream ID: %v", err)
	}

	// Build filter
	filter := bson.M{"stream_id": streamObjID}
	if status != "" {
		filter["payment_status"] = status
	}

	// Use goroutines for concurrent count and fetch operations for better performance
	type result struct {
		total      int64
		superChats []models.SuperChat
		err        error
	}

	countChan := make(chan result, 1)
	chatsChan := make(chan result, 1)

	// Goroutine 1: Count total documents
	go func() {
		total, err := scs.collection.CountDocuments(ctx, filter)
		countChan <- result{total: total, err: err}
	}()

	// Goroutine 2: Find super chats with pagination
	go func() {
		skip := (page - 1) * limit
		opts := options.Find().
			SetSkip(int64(skip)).
			SetLimit(int64(limit)).
			SetSort(bson.D{{Key: "created_at", Value: -1}})

		cursor, err := scs.collection.Find(ctx, filter, opts)
		if err != nil {
			chatsChan <- result{err: fmt.Errorf("failed to find super chats: %v", err)}
			return
		}
		defer cursor.Close(ctx)

		var superChats []models.SuperChat
		if err = cursor.All(ctx, &superChats); err != nil {
			chatsChan <- result{err: fmt.Errorf("failed to decode super chats: %v", err)}
			return
		}
		chatsChan <- result{superChats: superChats, err: nil}
	}()

	// Wait for both operations to complete
	countResult := <-countChan
	if countResult.err != nil {
		return nil, 0, countResult.err
	}

	chatsResult := <-chatsChan
	if chatsResult.err != nil {
		return nil, 0, chatsResult.err
	}

	return chatsResult.superChats, countResult.total, nil
}

// GetRecentSuperChats gets recent super chats for live display
func (scs *SuperChatService) GetRecentSuperChats(streamID string, minutes int) ([]models.SuperChat, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	streamObjID, err := primitive.ObjectIDFromHex(streamID)
	if err != nil {
		return nil, fmt.Errorf("invalid stream ID: %v", err)
	}

	// Get super chats from last N minutes
	cutoffTime := time.Now().Add(-time.Duration(minutes) * time.Minute)

	filter := bson.M{
		"stream_id":      streamObjID,
		"payment_status": "completed",
		"created_at":     bson.M{"$gte": cutoffTime},
	}

	// Sort by creation time (newest first), limit to 20 for performance
	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetLimit(20)

	cursor, err := scs.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find recent super chats: %v", err)
	}
	defer cursor.Close(ctx)

	var superChats []models.SuperChat
	if err = cursor.All(ctx, &superChats); err != nil {
		return nil, fmt.Errorf("failed to decode recent super chats: %v", err)
	}

	return superChats, nil
}

// GetStreamerSuperChatEarnings gets super chat earnings for a streamer
func (scs *SuperChatService) GetStreamerSuperChatEarnings(streamerID, startDate, endDate string) (*response.SuperChatEarningsResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	streamerObjID, err := primitive.ObjectIDFromHex(streamerID)
	if err != nil {
		return nil, fmt.Errorf("invalid streamer ID: %v", err)
	}

	// Build date filter
	filter := bson.M{
		"streamer_id":    streamerObjID,
		"payment_status": "completed",
	}

	if startDate != "" && endDate != "" {
		start, err := time.Parse("2006-01-02", startDate)
		if err != nil {
			return nil, fmt.Errorf("invalid start date format: %v", err)
		}
		end, err := time.Parse("2006-01-02", endDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end date format: %v", err)
		}
		end = end.Add(23*time.Hour + 59*time.Minute + 59*time.Second) // End of day

		filter["created_at"] = bson.M{
			"$gte": start,
			"$lte": end,
		}
	}

	// Aggregate earnings
	pipeline := []bson.M{
		{"$match": filter},
		{"$group": bson.M{
			"_id":          nil,
			"total_amount": bson.M{"$sum": "$amount"},
			"total_earned": bson.M{"$sum": "$streamer_share"},
			"total_count":  bson.M{"$sum": 1},
			"avg_amount":   bson.M{"$avg": "$amount"},
		}},
	}

	cursor, err := scs.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate earnings: %v", err)
	}
	defer cursor.Close(ctx)

	var result []bson.M
	if err = cursor.All(ctx, &result); err != nil {
		return nil, fmt.Errorf("failed to decode earnings: %v", err)
	}

	earnings := &response.SuperChatEarningsResponse{
		StreamerID:    streamerID,
		StartDate:     startDate,
		EndDate:       endDate,
		TotalAmount:   0,
		TotalEarned:   0,
		TotalCount:    0,
		AverageAmount: 0,
	}

	if len(result) > 0 {
		data := result[0]
		if totalAmount, ok := data["total_amount"].(float64); ok {
			earnings.TotalAmount = totalAmount
		}
		if totalEarned, ok := data["total_earned"].(float64); ok {
			earnings.TotalEarned = totalEarned
		}
		if totalCount, ok := data["total_count"].(int32); ok {
			earnings.TotalCount = int64(totalCount)
		}
		if avgAmount, ok := data["avg_amount"].(float64); ok {
			earnings.AverageAmount = avgAmount
		}
	}

	return earnings, nil
}

// GetSuperChatStats gets super chat statistics for admin dashboard
func (scs *SuperChatService) GetSuperChatStats(startDate, endDate string) (*response.SuperChatStatsResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Build date filter
	filter := bson.M{"payment_status": "completed"}

	if startDate != "" && endDate != "" {
		start, err := time.Parse("2006-01-02", startDate)
		if err != nil {
			return nil, fmt.Errorf("invalid start date format: %v", err)
		}
		end, err := time.Parse("2006-01-02", endDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end date format: %v", err)
		}
		end = end.Add(23*time.Hour + 59*time.Minute + 59*time.Second)

		filter["created_at"] = bson.M{
			"$gte": start,
			"$lte": end,
		}
	}

	// Aggregate overall stats
	pipeline := []bson.M{
		{"$match": filter},
		{"$group": bson.M{
			"_id":            nil,
			"total_amount":   bson.M{"$sum": "$amount"},
			"total_streamer": bson.M{"$sum": "$streamer_share"},
			"total_platform": bson.M{"$sum": "$admin_share"},
			"total_count":    bson.M{"$sum": 1},
			"avg_amount":     bson.M{"$avg": "$amount"},
			"max_amount":     bson.M{"$max": "$amount"},
			"min_amount":     bson.M{"$min": "$amount"},
		}},
	}

	cursor, err := scs.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate stats: %v", err)
	}
	defer cursor.Close(ctx)

	var result []bson.M
	if err = cursor.All(ctx, &result); err != nil {
		return nil, fmt.Errorf("failed to decode stats: %v", err)
	}

	stats := &response.SuperChatStatsResponse{
		StartDate:             startDate,
		EndDate:               endDate,
		TotalAmount:           0,
		TotalStreamerEarnings: 0,
		TotalPlatformEarnings: 0,
		TotalCount:            0,
		AverageAmount:         0,
		MaxAmount:             0,
		MinAmount:             0,
	}

	if len(result) > 0 {
		data := result[0]
		if totalAmount, ok := data["total_amount"].(float64); ok {
			stats.TotalAmount = totalAmount
		}
		if totalStreamer, ok := data["total_streamer"].(float64); ok {
			stats.TotalStreamerEarnings = totalStreamer
		}
		if totalPlatform, ok := data["total_platform"].(float64); ok {
			stats.TotalPlatformEarnings = totalPlatform
		}
		if totalCount, ok := data["total_count"].(int32); ok {
			stats.TotalCount = int64(totalCount)
		}
		if avgAmount, ok := data["avg_amount"].(float64); ok {
			stats.AverageAmount = avgAmount
		}
		if maxAmount, ok := data["max_amount"].(float64); ok {
			stats.MaxAmount = maxAmount
		}
		if minAmount, ok := data["min_amount"].(float64); ok {
			stats.MinAmount = minAmount
		}
	}

	return stats, nil
}

// RefundSuperChat refunds a super chat (admin only)
func (scs *SuperChatService) RefundSuperChat(superChatID, reason string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	superChatObjID, err := primitive.ObjectIDFromHex(superChatID)
	if err != nil {
		return fmt.Errorf("invalid super chat ID: %v", err)
	}

	// Find super chat
	var superChat models.SuperChat
	err = scs.collection.FindOne(ctx, bson.M{"_id": superChatObjID}).Decode(&superChat)
	if err != nil {
		return fmt.Errorf("super chat not found: %v", err)
	}

	if superChat.PaymentStatus != "completed" {
		return fmt.Errorf("can only refund completed super chats")
	}

	// Update super chat status
	update := bson.M{
		"$set": bson.M{
			"payment_status": "refunded",
			"updated_at":     time.Now(),
		},
	}

	_, err = scs.collection.UpdateOne(ctx, bson.M{"_id": superChatObjID}, update)
	if err != nil {
		return fmt.Errorf("failed to update super chat status: %v", err)
	}

	// TODO: Process actual refund with Razorpay
	// This would involve calling Razorpay's refund API

	return nil
}

// Helper functions
