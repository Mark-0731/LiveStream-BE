package controllers

import (
	"live-be/services"
	"live-be/utils"

	"github.com/gin-gonic/gin"
)

type PaymentController struct {
	paymentService *services.PaymentService
}

func NewPaymentController() *PaymentController {
	return &PaymentController{
		paymentService: services.NewPaymentService(),
	}
}

// Minimal stub implementations
func (pc *PaymentController) CreateJoiningFeeOrder(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (pc *PaymentController) CreateSuperChatOrder(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (pc *PaymentController) VerifyPayment(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (pc *PaymentController) GetPaymentHistory(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (pc *PaymentController) GetStreamPaymentSummary(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (pc *PaymentController) GetUserPaymentStats(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (pc *PaymentController) GetStreamerEarnings(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (pc *PaymentController) GetAdminDashboard(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}
