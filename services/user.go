package services

import (
	"context"
	"errors"
	"live-be/config"
	"live-be/models"
	"live-be/utils"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userCollection *mongo.Collection
}

func NewUserService() *UserService {
	return &UserService{
		userCollection: config.DB.Collection("users"),
	}
}

// CreateUser creates a new user
func (us *UserService) CreateUser(username, email, password, role string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Basic validation
	if username == "" {
		return nil, errors.New("username is required")
	}
	if email == "" {
		return nil, errors.New("email is required")
	}
	if password == "" {
		return nil, errors.New("password is required")
	}
	if role == "" {
		return nil, errors.New("role is required")
	}

	// Additional validation
	if len(username) < 3 {
		return nil, errors.New("username must be at least 3 characters long")
	}
	if len(password) < 6 {
		return nil, errors.New("password must be at least 6 characters long")
	}

	// Check if user already exists
	var existingUser models.User
	err := us.userCollection.FindOne(ctx, bson.M{"email": email}).Decode(&existingUser)
	if err == nil {
		return nil, errors.New("user with this email already exists")
	}
	if err != mongo.ErrNoDocuments {
		return nil, errors.New("database error during user existence check")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  username,
		Email:     email,
		Password:  string(hashedPassword),
		Role:      models.UserRole(role),
		Balance:   0.0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err = us.userCollection.InsertOne(ctx, user)
	if err != nil {
		return nil, errors.New("failed to create user")
	}

	return user, nil
}

// LoginUser authenticates user and returns JWT token
func (us *UserService) LoginUser(email, password string) (string, *models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	err := us.userCollection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	// Check password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(user.ID.Hex(), string(user.Role))
	if err != nil {
		return "", nil, err
	}

	return token, &user, nil
}

// GetUserByID gets user by ID
func (us *UserService) GetUserByID(userID string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	var user models.User
	err = us.userCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, errors.New("database error")
	}

	return &user, nil
}

// UpdateUser updates user information
func (us *UserService) UpdateUser(userID, username, email string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	update := bson.M{
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	}

	if username != "" {
		update["$set"].(bson.M)["username"] = username
	}

	if email != "" {
		// Check if email is already taken by another user
		var existingUser models.User
		err := us.userCollection.FindOne(ctx, bson.M{
			"email": email,
			"_id":   bson.M{"$ne": objID},
		}).Decode(&existingUser)
		if err == nil {
			return nil, errors.New("email already exists")
		}
		update["$set"].(bson.M)["email"] = email
	}

	_, err = us.userCollection.UpdateOne(ctx, bson.M{"_id": objID}, update)
	if err != nil {
		return nil, errors.New("failed to update user")
	}

	return us.GetUserByID(userID)
}
