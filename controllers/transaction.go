package controllers

import (
	"live-be/services"
	"live-be/utils"

	"github.com/gin-gonic/gin"
)

type TransactionController struct {
	transactionService *services.TransactionService
}

func NewTransactionController() *TransactionController {
	return &TransactionController{
		transactionService: services.NewTransactionService(),
	}
}

func (tc *TransactionController) GetUserTransactions(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (tc *TransactionController) GetTransactionHistory(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (tc *TransactionController) GetTransactionDetails(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (tc *TransactionController) GetStreamTransactions(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (tc *TransactionController) GetStreamerTransactions(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (tc *TransactionController) GetAdminTransactionStats(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}
