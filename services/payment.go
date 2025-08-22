package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"live-be/config"
	"live-be/models"
	"live-be/request"
	"live-be/response"
	"math"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Helper function to process payment data - no goroutines needed for simple data transformation
func processPaymentData(data struct {
	models.Payment `bson:",inline"`
	Stream         []models.Stream `bson:"stream"`
	Streamer       []models.User   `bson:"streamer"`
}) response.PaymentDetail {
	streamTitle := "Unknown Stream"
	if len(data.Stream) > 0 {
		streamTitle = data.Stream[0].Title
	}

	streamerName := "Unknown Streamer"
	if len(data.Streamer) > 0 {
		streamerName = data.Streamer[0].Username
	}

	return response.PaymentDetail{
		ID:              data.ID.Hex(),
		PaymentID:       data.PaymentID,
		PaymentType:     string(data.PaymentType),
		PayerName:       data.PayerName,
		StreamTitle:     streamTitle,
		StreamerName:    streamerName,
		Amount:          data.Amount,
		StreamerEarning: data.StreamerEarning,
		AdminEarning:    data.AdminEarning,
		Message:         data.Message,
		Status:          string(data.Status),
		CreatedAt:       data.CreatedAt,
	}
}

type PaymentService struct {
	paymentCollection *mongo.Collection
	streamCollection  *mongo.Collection
	userCollection    *mongo.Collection
	revenueService    *RevenueService
}

func NewPaymentService() *PaymentService {
	return &PaymentService{
		paymentCollection: config.DB.Collection("payments"),
		streamCollection:  config.DB.Collection("streams"),
		userCollection:    config.DB.Collection("users"),
		revenueService:    NewRevenueService(),
	}
}

// CreateJoiningFeeOrder creates order for one-time joining fee (100rs)
func (ps *PaymentService) CreateJoiningFeeOrder(req *request.CreateJoiningFeeOrderRequest) (*response.PaymentOrderResponse, error) {
	streamerID, err := primitive.ObjectIDFromHex(req.StreamerID)
	if err != nil {
		return nil, errors.New("invalid streamer ID")
	}

	// Check if user exists and is a streamer
	var user models.User
	err = ps.userCollection.FindOne(context.Background(), bson.M{"_id": streamerID, "role": "streamer"}).Decode(&user)
	if err != nil {
		return nil, errors.New("streamer not found")
	}

	// Check if already paid joining fee
	if user.HasPaidJoiningFee {
		return nil, errors.New("joining fee already paid")
	}

	// Create Razorpay order
	amount := int(config.AppConfig.StreamingCharge * 100) // Convert to paise
	orderData := map[string]any{
		"amount":   amount,
		"currency": "INR",
		"receipt":  fmt.Sprintf("joining_fee_%s", streamerID.Hex()),
	}

	order, err := config.RazorpayClient.Order.Create(orderData, nil)
	if err != nil {
		return nil, err
	}

	return &response.PaymentOrderResponse{
		OrderID:     order["id"].(string),
		Amount:      config.AppConfig.StreamingCharge, // Return amount in rupees for display
		Currency:    "INR",
		PaymentType: "joining_fee",
		Message:     "One-time joining fee for streamers",
	}, nil
}

// CreateStreamingChargeOrder - DEPRECATED - No longer needed
// Streams are now free after paying joining fee

// CreateSuperChatOrder - REMOVED: Moved to SuperChatService to avoid duplication
// Use SuperChatService.CreateSuperChatOrder() instead

// VerifyPayment verifies Razorpay payment and processes accordingly
func (ps *PaymentService) VerifyPayment(req *request.PaymentVerificationRequest) (*response.PaymentVerificationResponse, error) {
	// Verify signature
	if !ps.verifySignature(req.PaymentID, req.OrderID, req.Signature) {
		return &response.PaymentVerificationResponse{
			Success: false,
			Message: "Invalid payment signature",
		}, nil
	}

	// Fetch payment details from Razorpay
	payment, err := config.RazorpayClient.Payment.Fetch(req.PaymentID, nil, nil)
	if err != nil {
		return nil, err
	}

	if payment["status"] != "captured" {
		return &response.PaymentVerificationResponse{
			Success: false,
			Message: "Payment not captured",
		}, nil
	}

	// Process based on payment type
	if req.PaymentType == "joining_fee" {
		return ps.processJoiningFeePayment(req, payment)
	} else if req.PaymentType == "super_chat" {
		// Delegate super chat processing to SuperChatService to avoid duplication
		superChatService := NewSuperChatService()
		return superChatService.ProcessSuperChatPayment(req, payment)
	}

	return &response.PaymentVerificationResponse{
		Success: false,
		Message: "Invalid payment type",
	}, nil
}

func (ps *PaymentService) processJoiningFeePayment(req *request.PaymentVerificationRequest, payment map[string]any) (*response.PaymentVerificationResponse, error) {
	// Get the order details from Razorpay to extract streamer ID from receipt
	order, err := config.RazorpayClient.Order.Fetch(req.OrderID, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch order details: %v", err)
	}

	// Extract receipt from order
	orderReceipt, ok := order["receipt"].(string)
	if !ok || orderReceipt == "" {
		return &response.PaymentVerificationResponse{
			Success: false,
			Message: "Order receipt not found",
		}, nil
	}

	if !strings.Contains(orderReceipt, "joining_fee_") {
		return &response.PaymentVerificationResponse{
			Success: false,
			Message: "Invalid joining fee order",
		}, nil
	}

	// Extract streamer ID from receipt or order ID
	parts := strings.Split(orderReceipt, "joining_fee_")
	if len(parts) < 2 {
		return &response.PaymentVerificationResponse{
			Success: false,
			Message: "Invalid joining fee order format",
		}, nil
	}

	streamerIDStr := parts[1]
	streamerID, err := primitive.ObjectIDFromHex(streamerIDStr)
	if err != nil {
		return nil, errors.New("invalid streamer ID in order")
	}

	// Get streamer details
	var user models.User
	err = ps.userCollection.FindOne(context.Background(), bson.M{"_id": streamerID}).Decode(&user)
	if err != nil {
		return nil, err
	}

	// Check if already paid
	if user.HasPaidJoiningFee {
		return &response.PaymentVerificationResponse{
			Success: false,
			Message: "Joining fee already paid",
		}, nil
	}

	// Start MongoDB transaction for atomic operations
	session, err := ps.paymentCollection.Database().Client().StartSession()
	if err != nil {
		return nil, fmt.Errorf("failed to start MongoDB session: %v", err)
	}
	defer session.EndSession(context.Background())

	var paymentRecord *models.Payment

	// Execute all operations in a MongoDB transaction
	err = mongo.WithSession(context.Background(), session, func(sc mongo.SessionContext) error {
		// Start transaction
		if err := session.StartTransaction(); err != nil {
			return fmt.Errorf("failed to start transaction: %v", err)
		}

		// Create payment record
		now := time.Now()
		paymentRecord = &models.Payment{
			ID:          primitive.NewObjectID(),
			PaymentID:   req.PaymentID,
			OrderID:     req.OrderID,
			PaymentType: models.PaymentTypeJoiningFee,
			PayerID:     &streamerID,
			PayerName:   user.Username,
			StreamerID:  streamerID,
			Amount:      config.AppConfig.StreamingCharge,
			// Use centralized revenue calculation for joining fee (100% admin)
			StreamerEarning: 0,                                // Joining fee: 0% to streamer
			AdminEarning:    config.AppConfig.StreamingCharge, // Joining fee: 100% to admin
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
			CreatedAt: now,
			UpdatedAt: now,
		}

		// Insert payment record
		_, err := ps.paymentCollection.InsertOne(sc, paymentRecord)
		if err != nil {
			session.AbortTransaction(sc)
			return fmt.Errorf("failed to create payment record: %v", err)
		}

		// Update user to mark joining fee as paid
		_, err = ps.userCollection.UpdateOne(
			sc,
			bson.M{"_id": streamerID},
			bson.M{
				"$set": bson.M{
					"has_paid_joining_fee": true,
					"joining_fee_paid_at":  &now,
					"updated_at":           now,
				},
			},
		)
		if err != nil {
			session.AbortTransaction(sc)
			return fmt.Errorf("failed to update user: %v", err)
		}

		// Commit transaction
		if err := session.CommitTransaction(sc); err != nil {
			return fmt.Errorf("failed to commit transaction: %v", err)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("joining fee payment processing failed: %v", err)
	}

	// Distribute revenue (100% to admin for joining fee)
	err = ps.revenueService.DistributeRevenue(
		context.Background(),
		paymentRecord.ID,
		streamerID,
		config.AppConfig.StreamingCharge,
		"Joining Fee",
		models.PaymentTypeJoiningFee,
	)
	if err != nil {
		return nil, fmt.Errorf("payment verified but revenue distribution failed: %v", err)
	}

	return &response.PaymentVerificationResponse{
		Success:   true,
		Message:   "🎉 Joining fee payment successful! Welcome to the platform! You can now create streams.",
		PaymentID: req.PaymentID,
	}, nil
}

// processStreamingChargePayment - REMOVED
// Streams are now free after paying joining fee
// processSuperChatPayment - REMOVED: Moved to SuperChatService to eliminate duplication
// This function is now handled by SuperChatService.ProcessSuperChatPayment()

// GetPaymentHistory gets payment history with filters - OPTIMIZED with $facet
func (ps *PaymentService) GetPaymentHistory(req *request.PaymentHistoryRequest) (*response.PaymentHistoryResponse, error) {
	filter := bson.M{}

	// Apply filters
	if req.UserID != "" {
		userID, err := primitive.ObjectIDFromHex(req.UserID)
		if err == nil {
			filter["payer_id"] = userID
		}
	}

	if req.StreamID != "" {
		streamID, err := primitive.ObjectIDFromHex(req.StreamID)
		if err == nil {
			filter["stream_id"] = streamID
		}
	}

	if req.StreamerID != "" {
		streamerID, err := primitive.ObjectIDFromHex(req.StreamerID)
		if err == nil {
			filter["streamer_id"] = streamerID
		}
	}

	if req.PaymentType != "" {
		filter["payment_type"] = req.PaymentType
	}

	if req.Status != "" {
		filter["status"] = req.Status
	}

	// Pagination
	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 10
	}
	skip := (page - 1) * limit

	// 🚀 OPTIMIZED: Use context with timeout to prevent hanging queries
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// 🚀 OPTIMIZED: Use $facet to get count and data in single query
	pipeline := []bson.M{
		{"$match": filter},
		{"$lookup": bson.M{
			"from":         "streams",
			"localField":   "stream_id",
			"foreignField": "_id",
			"as":           "stream",
		}},
		{"$lookup": bson.M{
			"from":         "users",
			"localField":   "streamer_id",
			"foreignField": "_id",
			"as":           "streamer",
		}},
		{"$facet": bson.M{
			"data": []bson.M{
				{"$sort": bson.M{"created_at": -1}},
				{"$skip": skip},
				{"$limit": limit},
			},
			"count": []bson.M{
				{"$count": "total"},
			},
		}},
	}

	cursor, err := ps.paymentCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var result struct {
		Data []struct {
			models.Payment `bson:",inline"`
			Stream         []models.Stream `bson:"stream"`
			Streamer       []models.User   `bson:"streamer"`
		} `bson:"data"`
		Count []struct {
			Total int `bson:"total"`
		} `bson:"count"`
	}

	if cursor.Next(context.Background()) {
		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}
	}

	// Extract total count
	total := 0
	if len(result.Count) > 0 {
		total = result.Count[0].Total
	}

	// 🚀 OPTIMIZED: Process payments concurrently using goroutines
	payments := make([]response.PaymentDetail, len(result.Data))

	// Simple loop for processing payments - no need for goroutines here
	for i, data := range result.Data {
		payments[i] = processPaymentData(data)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &response.PaymentHistoryResponse{
		Payments:   payments,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

// GetStreamPaymentSummary gets payment summary for a specific stream - OPTIMIZED with $facet and goroutines
func (ps *PaymentService) GetStreamPaymentSummary(streamID string) (*response.PaymentSummaryResponse, error) {
	streamObjID, err := primitive.ObjectIDFromHex(streamID)
	if err != nil {
		return nil, errors.New("invalid stream ID")
	}

	// 🚀 OPTIMIZED: Use goroutines to fetch stream details and payment data concurrently
	type streamResult struct {
		stream models.Stream
		err    error
	}

	type paymentResult struct {
		summary models.PaymentSummary
		recent  []response.PaymentDetail
		err     error
	}

	streamChan := make(chan streamResult, 1)
	paymentChan := make(chan paymentResult, 1)

	// Goroutine 1: Get stream details
	go func() {
		var stream models.Stream
		err := ps.streamCollection.FindOne(context.Background(), bson.M{"_id": streamObjID}).Decode(&stream)
		streamChan <- streamResult{stream: stream, err: err}
	}()

	// Goroutine 2: Get payment summary and recent payments using $facet
	go func() {
		// 🚀 OPTIMIZED: Use $facet to get summary and recent payments in single query
		pipeline := []bson.M{
			{"$match": bson.M{"stream_id": streamObjID}},
			{"$lookup": bson.M{
				"from":         "streams",
				"localField":   "stream_id",
				"foreignField": "_id",
				"as":           "stream",
			}},
			{"$lookup": bson.M{
				"from":         "users",
				"localField":   "streamer_id",
				"foreignField": "_id",
				"as":           "streamer",
			}},
			{"$facet": bson.M{
				"summary": []bson.M{
					{"$group": bson.M{
						"_id":              "$stream_id",
						"total_payments":   bson.M{"$sum": 1},
						"total_amount":     bson.M{"$sum": "$amount"},
						"streamer_earned":  bson.M{"$sum": "$streamer_earning"},
						"admin_earned":     bson.M{"$sum": "$admin_earning"},
						"super_chat_count": bson.M{"$sum": bson.M{"$cond": []interface{}{bson.M{"$eq": []string{"$payment_type", "super_chat"}}, 1, 0}}},
						"streaming_charge": bson.M{"$sum": bson.M{"$cond": []interface{}{bson.M{"$eq": []string{"$payment_type", "streaming_charge"}}, "$amount", 0}}},
					}},
				},
				"recent": []bson.M{
					{"$sort": bson.M{"created_at": -1}},
					{"$limit": 10},
				},
			}},
		}

		cursor, err := ps.paymentCollection.Aggregate(context.Background(), pipeline)
		if err != nil {
			paymentChan <- paymentResult{err: err}
			return
		}
		defer cursor.Close(context.Background())

		var result struct {
			Summary []struct {
				ID              primitive.ObjectID `bson:"_id"`
				TotalPayments   int                `bson:"total_payments"`
				TotalAmount     float64            `bson:"total_amount"`
				StreamerEarned  float64            `bson:"streamer_earned"`
				AdminEarned     float64            `bson:"admin_earned"`
				SuperChatCount  int                `bson:"super_chat_count"`
				StreamingCharge float64            `bson:"streaming_charge"`
			} `bson:"summary"`
			Recent []struct {
				models.Payment `bson:",inline"`
				Stream         []models.Stream `bson:"stream"`
				Streamer       []models.User   `bson:"streamer"`
			} `bson:"recent"`
		}

		var summary models.PaymentSummary
		var recentPayments []response.PaymentDetail

		if cursor.Next(context.Background()) {
			if err := cursor.Decode(&result); err != nil {
				paymentChan <- paymentResult{err: err}
				return
			}

			// Process summary
			if len(result.Summary) > 0 {
				s := result.Summary[0]
				summary = models.PaymentSummary{
					StreamID:        streamObjID,
					StreamerID:      primitive.NilObjectID, // Will be set from stream data
					StreamTitle:     "",                    // Will be set from stream data
					TotalPayments:   s.TotalPayments,
					TotalAmount:     s.TotalAmount,
					StreamerEarned:  s.StreamerEarned,
					AdminEarned:     s.AdminEarned,
					SuperChatCount:  s.SuperChatCount,
					StreamingCharge: s.StreamingCharge,
				}
			}

			// Process recent payments concurrently
			recentPayments = make([]response.PaymentDetail, len(result.Recent))
			jobs := make(chan int, len(result.Recent))
			results := make(chan struct {
				index   int
				payment response.PaymentDetail
			}, len(result.Recent))

			// Start worker goroutines for processing recent payments
			numWorkers := 3
			if len(result.Recent) < numWorkers {
				numWorkers = len(result.Recent)
			}

			for w := 0; w < numWorkers; w++ {
				go func() {
					for i := range jobs {
						data := result.Recent[i]

						streamTitle := "Unknown Stream"
						if len(data.Stream) > 0 {
							streamTitle = data.Stream[0].Title
						}

						streamerName := "Unknown Streamer"
						if len(data.Streamer) > 0 {
							streamerName = data.Streamer[0].Username
						}

						payment := response.PaymentDetail{
							ID:              data.ID.Hex(),
							PaymentID:       data.PaymentID,
							PaymentType:     string(data.PaymentType),
							PayerName:       data.PayerName,
							StreamTitle:     streamTitle,
							StreamerName:    streamerName,
							Amount:          data.Amount,
							StreamerEarning: data.StreamerEarning,
							AdminEarning:    data.AdminEarning,
							Message:         data.Message,
							Status:          string(data.Status),
							CreatedAt:       data.CreatedAt,
						}

						results <- struct {
							index   int
							payment response.PaymentDetail
						}{index: i, payment: payment}
					}
				}()
			}

			// Send jobs
			for i := range result.Recent {
				jobs <- i
			}
			close(jobs)

			// Collect results
			for i := 0; i < len(result.Recent); i++ {
				res := <-results
				recentPayments[res.index] = res.payment
			}
		}

		paymentChan <- paymentResult{summary: summary, recent: recentPayments, err: nil}
	}()

	// Wait for both goroutines to complete
	streamRes := <-streamChan
	paymentRes := <-paymentChan

	if streamRes.err != nil {
		return nil, streamRes.err
	}
	if paymentRes.err != nil {
		return nil, paymentRes.err
	}

	// Complete summary with stream data
	paymentRes.summary.StreamerID = streamRes.stream.StreamerID
	paymentRes.summary.StreamTitle = streamRes.stream.Title

	return &response.PaymentSummaryResponse{
		Summary: paymentRes.summary,
		Recent:  paymentRes.recent,
	}, nil
}

// GetUserPaymentStats gets payment statistics for a user - OPTIMIZED with goroutines and $facet
func (ps *PaymentService) GetUserPaymentStats(userID string) (*response.UserPaymentStatsResponse, error) {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	// 🚀 OPTIMIZED: Use goroutines to fetch user details and payment data concurrently
	type userResult struct {
		user models.User
		err  error
	}

	type paymentStatsResult struct {
		stats  models.UserPaymentHistory
		recent []response.PaymentDetail
		err    error
	}

	userChan := make(chan userResult, 1)
	statsChan := make(chan paymentStatsResult, 1)

	// Goroutine 1: Get user details
	go func() {
		var user models.User
		err := ps.userCollection.FindOne(context.Background(), bson.M{"_id": userObjID}).Decode(&user)
		userChan <- userResult{user: user, err: err}
	}()

	// Goroutine 2: Get payment stats and recent payments using $facet
	go func() {
		// 🚀 OPTIMIZED: Use $facet to get stats and recent payments in single query
		pipeline := []bson.M{
			{"$match": bson.M{"payer_id": userObjID}},
			{"$lookup": bson.M{
				"from":         "streams",
				"localField":   "stream_id",
				"foreignField": "_id",
				"as":           "stream",
			}},
			{"$lookup": bson.M{
				"from":         "users",
				"localField":   "streamer_id",
				"foreignField": "_id",
				"as":           "streamer",
			}},
			{"$facet": bson.M{
				"stats": []bson.M{
					{"$group": bson.M{
						"_id":               "$payer_id",
						"total_spent":       bson.M{"$sum": "$amount"},
						"streaming_charges": bson.M{"$sum": bson.M{"$cond": []interface{}{bson.M{"$eq": []string{"$payment_type", "streaming_charge"}}, "$amount", 0}}},
						"super_chat_spent":  bson.M{"$sum": bson.M{"$cond": []interface{}{bson.M{"$eq": []string{"$payment_type", "super_chat"}}, "$amount", 0}}},
						"payment_count":     bson.M{"$sum": 1},
						"last_payment":      bson.M{"$max": "$created_at"},
					}},
				},
				"recent": []bson.M{
					{"$sort": bson.M{"created_at": -1}},
					{"$limit": 10},
				},
			}},
		}

		cursor, err := ps.paymentCollection.Aggregate(context.Background(), pipeline)
		if err != nil {
			statsChan <- paymentStatsResult{err: err}
			return
		}
		defer cursor.Close(context.Background())

		var result struct {
			Stats []struct {
				ID               primitive.ObjectID `bson:"_id"`
				TotalSpent       float64            `bson:"total_spent"`
				StreamingCharges float64            `bson:"streaming_charges"`
				SuperChatSpent   float64            `bson:"super_chat_spent"`
				PaymentCount     int                `bson:"payment_count"`
				LastPayment      time.Time          `bson:"last_payment"`
			} `bson:"stats"`
			Recent []struct {
				models.Payment `bson:",inline"`
				Stream         []models.Stream `bson:"stream"`
				Streamer       []models.User   `bson:"streamer"`
			} `bson:"recent"`
		}

		var userStats models.UserPaymentHistory
		var recentPayments []response.PaymentDetail

		if cursor.Next(context.Background()) {
			if err := cursor.Decode(&result); err != nil {
				statsChan <- paymentStatsResult{err: err}
				return
			}

			// Process stats
			if len(result.Stats) > 0 {
				s := result.Stats[0]
				userStats = models.UserPaymentHistory{
					UserID:           userObjID,
					Username:         "", // Will be set from user data
					TotalSpent:       s.TotalSpent,
					StreamingCharges: s.StreamingCharges,
					SuperChatSpent:   s.SuperChatSpent,
					PaymentCount:     s.PaymentCount,
					LastPayment:      s.LastPayment,
				}
			}

			// 🚀 OPTIMIZED: Process recent payments concurrently
			recentPayments = make([]response.PaymentDetail, len(result.Recent))
			if len(result.Recent) > 0 {
				jobs := make(chan int, len(result.Recent))
				results := make(chan struct {
					index   int
					payment response.PaymentDetail
				}, len(result.Recent))

				// Worker goroutines
				numWorkers := 3
				if len(result.Recent) < numWorkers {
					numWorkers = len(result.Recent)
				}

				for w := 0; w < numWorkers; w++ {
					go func() {
						for i := range jobs {
							data := result.Recent[i]

							streamTitle := "Unknown Stream"
							if len(data.Stream) > 0 {
								streamTitle = data.Stream[0].Title
							}

							streamerName := "Unknown Streamer"
							if len(data.Streamer) > 0 {
								streamerName = data.Streamer[0].Username
							}

							payment := response.PaymentDetail{
								ID:              data.ID.Hex(),
								PaymentID:       data.PaymentID,
								PaymentType:     string(data.PaymentType),
								PayerName:       data.PayerName,
								StreamTitle:     streamTitle,
								StreamerName:    streamerName,
								Amount:          data.Amount,
								StreamerEarning: data.StreamerEarning,
								AdminEarning:    data.AdminEarning,
								Message:         data.Message,
								Status:          string(data.Status),
								CreatedAt:       data.CreatedAt,
							}

							results <- struct {
								index   int
								payment response.PaymentDetail
							}{index: i, payment: payment}
						}
					}()
				}

				// Send jobs
				for i := range result.Recent {
					jobs <- i
				}
				close(jobs)

				// Collect results
				for i := 0; i < len(result.Recent); i++ {
					res := <-results
					recentPayments[res.index] = res.payment
				}
			}
		}

		statsChan <- paymentStatsResult{stats: userStats, recent: recentPayments, err: nil}
	}()

	// Wait for both goroutines
	userRes := <-userChan
	statsRes := <-statsChan

	if userRes.err != nil {
		return nil, userRes.err
	}
	if statsRes.err != nil {
		return nil, statsRes.err
	}

	// Complete stats with user data
	statsRes.stats.Username = userRes.user.Username

	return &response.UserPaymentStatsResponse{
		UserStats:      statsRes.stats,
		RecentPayments: statsRes.recent,
	}, nil
}

// GetStreamerEarnings gets earnings statistics for a streamer - OPTIMIZED with goroutines and $facet
func (ps *PaymentService) GetStreamerEarnings(streamerID string) (*response.StreamerEarningsResponse, error) {
	streamerObjID, err := primitive.ObjectIDFromHex(streamerID)
	if err != nil {
		return nil, errors.New("invalid streamer ID")
	}

	// 🚀 OPTIMIZED: Use goroutines to fetch all data concurrently
	type streamerResult struct {
		user models.User
		err  error
	}

	type earningsResult struct {
		stats  models.StreamerEarnings
		recent []response.PaymentDetail
		err    error
	}

	type streamStatsResult struct {
		count        int64
		totalViewers int
		lastStream   time.Time
		err          error
	}

	streamerChan := make(chan streamerResult, 1)
	earningsChan := make(chan earningsResult, 1)
	streamStatsChan := make(chan streamStatsResult, 1)

	// Goroutine 1: Get streamer details
	go func() {
		var streamer models.User
		err := ps.userCollection.FindOne(context.Background(), bson.M{"_id": streamerObjID}).Decode(&streamer)
		streamerChan <- streamerResult{user: streamer, err: err}
	}()

	// Goroutine 2: Get earnings and recent payments using $facet
	go func() {
		// 🚀 OPTIMIZED: Use $facet to get earnings stats and recent payments in single query
		pipeline := []bson.M{
			{"$match": bson.M{"streamer_id": streamerObjID}},
			{"$lookup": bson.M{
				"from":         "streams",
				"localField":   "stream_id",
				"foreignField": "_id",
				"as":           "stream",
			}},
			{"$lookup": bson.M{
				"from":         "users",
				"localField":   "streamer_id",
				"foreignField": "_id",
				"as":           "streamer",
			}},
			{"$facet": bson.M{
				"earnings": []bson.M{
					{"$group": bson.M{
						"_id":               "$streamer_id",
						"total_earned":      bson.M{"$sum": "$streamer_earning"},
						"super_chat_earned": bson.M{"$sum": bson.M{"$cond": []interface{}{bson.M{"$eq": []string{"$payment_type", "super_chat"}}, "$streamer_earning", 0}}},
					}},
				},
				"recent": []bson.M{
					{"$sort": bson.M{"created_at": -1}},
					{"$limit": 10},
				},
			}},
		}

		cursor, err := ps.paymentCollection.Aggregate(context.Background(), pipeline)
		if err != nil {
			earningsChan <- earningsResult{err: err}
			return
		}
		defer cursor.Close(context.Background())

		var result struct {
			Earnings []struct {
				ID              primitive.ObjectID `bson:"_id"`
				TotalEarned     float64            `bson:"total_earned"`
				SuperChatEarned float64            `bson:"super_chat_earned"`
			} `bson:"earnings"`
			Recent []struct {
				models.Payment `bson:",inline"`
				Stream         []models.Stream `bson:"stream"`
				Streamer       []models.User   `bson:"streamer"`
			} `bson:"recent"`
		}

		var earningsStats models.StreamerEarnings
		var recentPayments []response.PaymentDetail

		if cursor.Next(context.Background()) {
			if err := cursor.Decode(&result); err != nil {
				earningsChan <- earningsResult{err: err}
				return
			}

			// Process earnings
			if len(result.Earnings) > 0 {
				e := result.Earnings[0]
				earningsStats = models.StreamerEarnings{
					StreamerID:      streamerObjID,
					Username:        "", // Will be set from streamer data
					TotalEarned:     e.TotalEarned,
					SuperChatEarned: e.SuperChatEarned,
					StreamCount:     0,           // Will be set from stream stats
					TotalViewers:    0,           // Will be set from stream stats
					LastStream:      time.Time{}, // Will be set from stream stats
				}
			}

			// 🚀 OPTIMIZED: Process recent payments concurrently
			recentPayments = make([]response.PaymentDetail, len(result.Recent))
			if len(result.Recent) > 0 {
				jobs := make(chan int, len(result.Recent))
				results := make(chan struct {
					index   int
					payment response.PaymentDetail
				}, len(result.Recent))

				// Worker goroutines
				numWorkers := 3
				if len(result.Recent) < numWorkers {
					numWorkers = len(result.Recent)
				}

				for w := 0; w < numWorkers; w++ {
					go func() {
						for i := range jobs {
							data := result.Recent[i]

							streamTitle := "Unknown Stream"
							if len(data.Stream) > 0 {
								streamTitle = data.Stream[0].Title
							}

							streamerName := "Unknown Streamer"
							if len(data.Streamer) > 0 {
								streamerName = data.Streamer[0].Username
							}

							payment := response.PaymentDetail{
								ID:              data.ID.Hex(),
								PaymentID:       data.PaymentID,
								PaymentType:     string(data.PaymentType),
								PayerName:       data.PayerName,
								StreamTitle:     streamTitle,
								StreamerName:    streamerName,
								Amount:          data.Amount,
								StreamerEarning: data.StreamerEarning,
								AdminEarning:    data.AdminEarning,
								Message:         data.Message,
								Status:          string(data.Status),
								CreatedAt:       data.CreatedAt,
							}

							results <- struct {
								index   int
								payment response.PaymentDetail
							}{index: i, payment: payment}
						}
					}()
				}

				// Send jobs
				for i := range result.Recent {
					jobs <- i
				}
				close(jobs)

				// Collect results
				for i := 0; i < len(result.Recent); i++ {
					res := <-results
					recentPayments[res.index] = res.payment
				}
			}
		}

		earningsChan <- earningsResult{stats: earningsStats, recent: recentPayments, err: nil}
	}()

	// Goroutine 3: Get stream statistics using $facet
	go func() {
		// 🚀 OPTIMIZED: Use $facet to get stream count and viewer stats in single query
		pipeline := []bson.M{
			{"$match": bson.M{"streamer_id": streamerObjID}},
			{"$facet": bson.M{
				"count": []bson.M{
					{"$count": "total"},
				},
				"viewers": []bson.M{
					{"$group": bson.M{
						"_id":           nil,
						"total_viewers": bson.M{"$sum": "$viewer_count"},
						"last_stream":   bson.M{"$max": "$created_at"},
					}},
				},
			}},
		}

		cursor, err := ps.streamCollection.Aggregate(context.Background(), pipeline)
		if err != nil {
			streamStatsChan <- streamStatsResult{err: err}
			return
		}
		defer cursor.Close(context.Background())

		var result struct {
			Count []struct {
				Total int64 `bson:"total"`
			} `bson:"count"`
			Viewers []struct {
				TotalViewers int       `bson:"total_viewers"`
				LastStream   time.Time `bson:"last_stream"`
			} `bson:"viewers"`
		}

		var streamCount int64
		var totalViewers int
		var lastStream time.Time

		if cursor.Next(context.Background()) {
			if err := cursor.Decode(&result); err != nil {
				streamStatsChan <- streamStatsResult{err: err}
				return
			}

			if len(result.Count) > 0 {
				streamCount = result.Count[0].Total
			}

			if len(result.Viewers) > 0 {
				totalViewers = result.Viewers[0].TotalViewers
				lastStream = result.Viewers[0].LastStream
			}
		}

		streamStatsChan <- streamStatsResult{
			count:        streamCount,
			totalViewers: totalViewers,
			lastStream:   lastStream,
			err:          nil,
		}
	}()

	// Wait for all goroutines
	streamerRes := <-streamerChan
	earningsRes := <-earningsChan
	streamStatsRes := <-streamStatsChan

	if streamerRes.err != nil {
		return nil, streamerRes.err
	}
	if earningsRes.err != nil {
		return nil, earningsRes.err
	}
	if streamStatsRes.err != nil {
		return nil, streamStatsRes.err
	}

	// Complete earnings stats with all data
	earningsRes.stats.Username = streamerRes.user.Username
	earningsRes.stats.StreamCount = int(streamStatsRes.count)
	earningsRes.stats.TotalViewers = streamStatsRes.totalViewers
	earningsRes.stats.LastStream = streamStatsRes.lastStream

	return &response.StreamerEarningsResponse{
		EarningsStats:  earningsRes.stats,
		RecentEarnings: earningsRes.recent,
	}, nil
}

// GetAdminDashboard gets comprehensive admin dashboard data
func (ps *PaymentService) GetAdminDashboard() (*response.AdminDashboardResponse, error) {
	// Get total revenue and earnings breakdown
	pipeline := []bson.M{
		{"$group": bson.M{
			"_id":               nil,
			"total_revenue":     bson.M{"$sum": "$amount"},
			"admin_earnings":    bson.M{"$sum": "$admin_earning"},
			"streamer_earnings": bson.M{"$sum": "$streamer_earning"},
			"total_super_chats": bson.M{"$sum": bson.M{"$cond": []interface{}{bson.M{"$eq": []string{"$payment_type", "super_chat"}}, 1, 0}}},
		}},
	}

	cursor, err := ps.paymentCollection.Aggregate(context.Background(), pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var totalRevenue, adminEarnings, streamerEarnings float64
	var totalSuperChats int

	if cursor.Next(context.Background()) {
		var result struct {
			TotalRevenue     float64 `bson:"total_revenue"`
			AdminEarnings    float64 `bson:"admin_earnings"`
			StreamerEarnings float64 `bson:"streamer_earnings"`
			TotalSuperChats  int     `bson:"total_super_chats"`
		}
		cursor.Decode(&result)
		totalRevenue = result.TotalRevenue
		adminEarnings = result.AdminEarnings
		streamerEarnings = result.StreamerEarnings
		totalSuperChats = result.TotalSuperChats
	}

	// Get stream counts
	totalStreams, _ := ps.streamCollection.CountDocuments(context.Background(), bson.M{})
	activeStreams, _ := ps.streamCollection.CountDocuments(context.Background(), bson.M{"is_live": true})

	// Get top streamers
	topStreamersPipeline := []bson.M{
		{"$match": bson.M{"payment_type": "super_chat"}},
		{"$group": bson.M{
			"_id":          "$streamer_id",
			"total_earned": bson.M{"$sum": "$streamer_earning"},
		}},
		{"$lookup": bson.M{
			"from":         "users",
			"localField":   "_id",
			"foreignField": "_id",
			"as":           "streamer",
		}},
		{"$sort": bson.M{"total_earned": -1}},
		{"$limit": 5},
	}

	topCursor, err := ps.paymentCollection.Aggregate(context.Background(), topStreamersPipeline)
	if err != nil {
		return nil, err
	}
	defer topCursor.Close(context.Background())

	var topStreamers []models.StreamerEarnings
	for topCursor.Next(context.Background()) {
		var result struct {
			ID          primitive.ObjectID `bson:"_id"`
			TotalEarned float64            `bson:"total_earned"`
			Streamer    []models.User      `bson:"streamer"`
		}
		topCursor.Decode(&result)

		username := "Unknown"
		if len(result.Streamer) > 0 {
			username = result.Streamer[0].Username
		}

		topStreamers = append(topStreamers, models.StreamerEarnings{
			StreamerID:  result.ID,
			Username:    username,
			TotalEarned: result.TotalEarned,
		})
	}

	// Get recent payments
	recentReq := &request.PaymentHistoryRequest{
		Page:  1,
		Limit: 10,
	}
	recentPayments, err := ps.GetPaymentHistory(recentReq)
	if err != nil {
		return nil, err
	}

	// Get payments by type
	paymentsByType := map[string]float64{
		"streaming_charge": 0,
		"super_chat":       0,
	}

	typePipeline := []bson.M{
		{"$group": bson.M{
			"_id":    "$payment_type",
			"amount": bson.M{"$sum": "$amount"},
		}},
	}

	typeCursor, err := ps.paymentCollection.Aggregate(context.Background(), typePipeline)
	if err == nil {
		defer typeCursor.Close(context.Background())
		for typeCursor.Next(context.Background()) {
			var result struct {
				ID     string  `bson:"_id"`
				Amount float64 `bson:"amount"`
			}
			typeCursor.Decode(&result)
			paymentsByType[result.ID] = result.Amount
		}
	}

	return &response.AdminDashboardResponse{
		TotalRevenue:     totalRevenue,
		AdminEarnings:    adminEarnings,
		StreamerEarnings: streamerEarnings,
		TotalStreams:     int(totalStreams),
		ActiveStreams:    int(activeStreams),
		TotalSuperChats:  totalSuperChats,
		TopStreamers:     topStreamers,
		RecentPayments:   recentPayments.Payments,
		PaymentsByType:   paymentsByType,
	}, nil
}

// Helper functions
func (ps *PaymentService) verifySignature(paymentID, orderID, signature string) bool {
	secret := config.AppConfig.RazorpayKeySecret
	data := orderID + "|" + paymentID

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}
