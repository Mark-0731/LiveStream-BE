package services

import (
	"context"
	"fmt"
	"live-be/config"
	"live-be/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type RevenueService struct {
	userCollection        *mongo.Collection
	transactionCollection *mongo.Collection
}

func NewRevenueService() *RevenueService {
	return &RevenueService{
		userCollection:        config.DB.Collection("users"),
		transactionCollection: config.DB.Collection("transactions"),
	}
}

// DistributeRevenue distributes revenue in real-time when payment is made using MongoDB transactions
func (rs *RevenueService) DistributeRevenue(ctx context.Context, paymentID primitive.ObjectID, streamerID primitive.ObjectID, amount float64, streamTitle string, paymentType models.PaymentType) error {
	// Start MongoDB session for transaction
	session, err := rs.userCollection.Database().Client().StartSession()
	if err != nil {
		return fmt.Errorf("failed to start MongoDB session: %v", err)
	}
	defer session.EndSession(ctx)

	// Execute all operations in a MongoDB transaction
	err = mongo.WithSession(ctx, session, func(sc mongo.SessionContext) error {
		// Start transaction
		if err := session.StartTransaction(); err != nil {
			return fmt.Errorf("failed to start transaction: %v", err)
		}

		// Distribute revenue based on payment type
		var distributionErr error
		switch paymentType {
		case models.PaymentTypeSuperChat:
			distributionErr = rs.distributeSuperChatRevenue(sc, paymentID, streamerID, amount, streamTitle)
		case models.PaymentTypeJoiningFee:
			distributionErr = rs.distributeJoiningFeeRevenue(sc, paymentID, amount, streamTitle)
		default:
			distributionErr = fmt.Errorf("unknown payment type: %s", paymentType)
		}

		if distributionErr != nil {
			// Abort transaction on error
			session.AbortTransaction(sc)
			return fmt.Errorf("revenue distribution failed: %v", distributionErr)
		}

		// Commit transaction if all operations succeed
		if err := session.CommitTransaction(sc); err != nil {
			return fmt.Errorf("failed to commit transaction: %v", err)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("transaction failed: %v", err)
	}

	return nil
}

// distributeSuperChatRevenue distributes super chat revenue (40% streamer, 60% admin)
func (rs *RevenueService) distributeSuperChatRevenue(ctx mongo.SessionContext, paymentID primitive.ObjectID, streamerID primitive.ObjectID, amount float64, streamTitle string) error {
	streamerEarning := amount * config.AppConfig.StreamerShare // 40%
	adminEarning := amount * config.AppConfig.AdminShare       // 60%

	// Get current streamer balance
	var streamer models.User
	err := rs.userCollection.FindOne(ctx, bson.M{"_id": streamerID}).Decode(&streamer)
	if err != nil {
		return fmt.Errorf("streamer not found: %v", err)
	}

	streamerBalanceBefore := streamer.Balance

	// Update streamer balance
	_, err = rs.userCollection.UpdateOne(
		ctx,
		bson.M{"_id": streamerID},
		bson.M{
			"$inc": bson.M{"balance": streamerEarning},
			"$set": bson.M{"updated_at": time.Now()},
		},
	)
	if err != nil {
		return fmt.Errorf("failed to update streamer balance: %v", err)
	}

	// Create streamer transaction record
	streamerTransaction := &models.Transaction{
		ID:            primitive.NewObjectID(),
		UserID:        streamerID,
		PaymentID:     paymentID,
		Type:          "credit",
		Amount:        streamerEarning,
		Description:   fmt.Sprintf("Super chat earning (40%%) from stream: %s", streamTitle),
		BalanceBefore: streamerBalanceBefore,
		BalanceAfter:  streamerBalanceBefore + streamerEarning,
		CreatedAt:     time.Now(),
	}

	_, err = rs.transactionCollection.InsertOne(ctx, streamerTransaction)
	if err != nil {
		return fmt.Errorf("failed to create streamer transaction: %v", err)
	}

	// Handle admin revenue
	return rs.addAdminRevenue(ctx, paymentID, adminEarning, fmt.Sprintf("Super chat commission (60%%) from stream: %s", streamTitle))
}

// distributeJoiningFeeRevenue distributes joining fee revenue (100% admin)
func (rs *RevenueService) distributeJoiningFeeRevenue(ctx mongo.SessionContext, paymentID primitive.ObjectID, amount float64, description string) error {
	// 100% goes to admin for joining fees
	return rs.addAdminRevenue(ctx, paymentID, amount, fmt.Sprintf("Joining fee (100%%) - %s", description))
}

// addAdminRevenue adds revenue to admin account
func (rs *RevenueService) addAdminRevenue(ctx mongo.SessionContext, paymentID primitive.ObjectID, amount float64, description string) error {
	// Find or create admin account
	var admin models.User
	err := rs.userCollection.FindOne(ctx, bson.M{"role": "admin"}).Decode(&admin)

	adminBalanceBefore := 0.0
	var adminID primitive.ObjectID

	if err != nil {
		// Create admin account if doesn't exist
		adminID = primitive.NewObjectID()
		adminAccount := &models.User{
			ID:        adminID,
			Username:  "admin",
			Email:     "admin@livestream.com",
			Password:  "", // Admin account for revenue tracking
			Role:      "admin",
			Balance:   amount,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		_, err = rs.userCollection.InsertOne(ctx, adminAccount)
		if err != nil {
			return fmt.Errorf("failed to create admin account: %v", err)
		}
	} else {
		// Update existing admin balance
		adminID = admin.ID
		adminBalanceBefore = admin.Balance
		_, err = rs.userCollection.UpdateOne(
			ctx,
			bson.M{"_id": admin.ID},
			bson.M{
				"$inc": bson.M{"balance": amount},
				"$set": bson.M{"updated_at": time.Now()},
			},
		)
		if err != nil {
			return fmt.Errorf("failed to update admin balance: %v", err)
		}
	}

	// Create admin transaction record
	adminTransaction := &models.Transaction{
		ID:            primitive.NewObjectID(),
		UserID:        adminID,
		PaymentID:     paymentID,
		Type:          "credit",
		Amount:        amount,
		Description:   description,
		BalanceBefore: adminBalanceBefore,
		BalanceAfter:  adminBalanceBefore + amount,
		CreatedAt:     time.Now(),
	}

	_, err = rs.transactionCollection.InsertOne(ctx, adminTransaction)
	if err != nil {
		return fmt.Errorf("failed to create admin transaction: %v", err)
	}

	return nil
}

// GetUserTransactions gets transaction history for a user
func (rs *RevenueService) GetUserTransactions(userID string, page, limit int) ([]models.Transaction, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid user ID: %v", err)
	}

	filter := bson.M{"user_id": objID}

	// Get total count
	total, err := rs.transactionCollection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Get transactions with pagination
	skip := (page - 1) * limit
	cursor, err := rs.transactionCollection.Find(
		ctx,
		filter,
		options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetSkip(int64(skip)).SetLimit(int64(limit)),
	)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var transactions []models.Transaction
	if err = cursor.All(ctx, &transactions); err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// GetRevenueStats gets overall revenue statistics - OPTIMIZED with $facet
func (rs *RevenueService) GetRevenueStats() (*RevenueStats, error) {
	// 🚀 OPTIMIZED: Use context with timeout to prevent hanging queries
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 🚀 OPTIMIZED: Use $facet to get both admin and streamer stats in single query
	pipeline := []bson.M{
		{"$facet": bson.M{
			"admin": []bson.M{
				{"$match": bson.M{"role": "admin"}},
				{"$group": bson.M{
					"_id":           nil,
					"total_revenue": bson.M{"$sum": "$balance"},
				}},
			},
			"streamers": []bson.M{
				{"$match": bson.M{"role": "streamer"}},
				{"$group": bson.M{
					"_id":            nil,
					"total_earnings": bson.M{"$sum": "$balance"},
				}},
			},
		}},
	}

	cursor, err := rs.userCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result struct {
		Admin []struct {
			TotalRevenue float64 `bson:"total_revenue"`
		} `bson:"admin"`
		Streamers []struct {
			TotalEarnings float64 `bson:"total_earnings"`
		} `bson:"streamers"`
	}

	var totalAdminRevenue, totalStreamerEarnings float64

	if cursor.Next(ctx) {
		cursor.Decode(&result)

		if len(result.Admin) > 0 {
			totalAdminRevenue = result.Admin[0].TotalRevenue
		}

		if len(result.Streamers) > 0 {
			totalStreamerEarnings = result.Streamers[0].TotalEarnings
		}
	}

	return &RevenueStats{
		TotalAdminRevenue:     totalAdminRevenue,
		TotalStreamerEarnings: totalStreamerEarnings,
		TotalRevenue:          totalAdminRevenue + totalStreamerEarnings,
	}, nil
}

type RevenueStats struct {
	TotalAdminRevenue     float64 `json:"total_admin_revenue"`
	TotalStreamerEarnings float64 `json:"total_streamer_earnings"`
	TotalRevenue          float64 `json:"total_revenue"`
}
