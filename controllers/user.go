package controllers

import (
	"live-be/services"
	"live-be/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService *services.UserService
}

func NewUserController() *UserController {
	return &UserController{
		userService: services.NewUserService(),
	}
}

// Register creates a new user account
func (uc *UserController) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
		Role     string `json:"role" binding:"required,oneof=streamer viewer"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInvalidInput, "Invalid request data", 400))
		return
	}

	// Additional validation
	if len(req.Username) < 3 {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"username": "must be at least 3 characters long"})
		return
	}
	if len(req.Password) < 6 {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"password": "must be at least 6 characters long"})
		return
	}

	user, err := uc.userService.CreateUser(req.Username, req.Email, req.Password, req.Role)
	if err != nil {
		// Handle specific error types
		switch {
		case strings.Contains(err.Error(), "already exists"):
			utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrResourceExists, "User with this email or username already exists", 409))
		case strings.Contains(err.Error(), "invalid email"):
			utils.RespondWithValidationError(c, "Validation failed", map[string]string{"email": "invalid email format"})
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	// Remove password from response
	user.Password = ""
	utils.RespondWithSuccess(c, 201, "User registered successfully", user)
}

// Login authenticates user and returns token
func (uc *UserController) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInvalidInput, "Invalid request data", 400))
		return
	}

	// Validate required fields
	if req.Email == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"email": "is required"})
		return
	}
	if req.Password == "" {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"password": "is required"})
		return
	}

	token, user, err := uc.userService.LoginUser(req.Email, req.Password)
	if err != nil {
		// Handle specific error types
		switch {
		case strings.Contains(err.Error(), "invalid credentials") || strings.Contains(err.Error(), "user not found"):
			utils.RespondWithAPIError(c, utils.ErrInvalidCredentialsError())
		case strings.Contains(err.Error(), "account suspended"):
			utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrForbidden, "Account has been suspended", 403))
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	// Remove password from response
	user.Password = ""

	response := map[string]interface{}{
		"token": token,
		"user":  user,
	}

	utils.RespondWithSuccess(c, 200, "Login successful", response)
}

// GetProfile gets user profile
func (uc *UserController) GetProfile(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		utils.RespondWithAPIError(c, utils.ErrUnauthorizedError())
		return
	}

	user, err := uc.userService.GetUserByID(userID)
	if err != nil {
		// Handle specific error types
		switch {
		case strings.Contains(err.Error(), "not found"):
			utils.RespondWithAPIError(c, utils.ErrResourceNotFoundError("User"))
		case strings.Contains(err.Error(), "invalid ID"):
			utils.RespondWithValidationError(c, "Validation failed", map[string]string{"user_id": "invalid format"})
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	// Remove password from response
	user.Password = ""
	utils.RespondWithSuccess(c, 200, "Profile retrieved successfully", user)
}

// UpdateProfile updates user profile
func (uc *UserController) UpdateProfile(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		utils.RespondWithAPIError(c, utils.ErrUnauthorizedError())
		return
	}

	var req struct {
		Username string `json:"username"`
		Email    string `json:"email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInvalidInput, "Invalid request data", 400))
		return
	}

	// Validate fields if provided
	if req.Username != "" && len(req.Username) < 3 {
		utils.RespondWithValidationError(c, "Validation failed", map[string]string{"username": "must be at least 3 characters long"})
		return
	}

	user, err := uc.userService.UpdateUser(userID, req.Username, req.Email)
	if err != nil {
		// Handle specific error types
		switch {
		case strings.Contains(err.Error(), "not found"):
			utils.RespondWithAPIError(c, utils.ErrResourceNotFoundError("User"))
		case strings.Contains(err.Error(), "already exists"):
			utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrResourceExists, "Username or email already exists", 409))
		case strings.Contains(err.Error(), "invalid email"):
			utils.RespondWithValidationError(c, "Validation failed", map[string]string{"email": "invalid email format"})
		default:
			utils.RespondWithAPIError(c, utils.ErrInternalServerError())
		}
		return
	}

	// Remove password from response
	user.Password = ""
	utils.RespondWithSuccess(c, 200, "Profile updated successfully", user)
}
