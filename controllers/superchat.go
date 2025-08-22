package controllers

import (
	"live-be/services"
	"live-be/utils"

	"github.com/gin-gonic/gin"
)

type SuperChatController struct {
	superChatService *services.SuperChatService
}

func NewSuperChatController() *SuperChatController {
	return &SuperChatController{
		superChatService: services.NewSuperChatService(),
	}
}

func (sc *SuperChatController) SendSuperChat(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (sc *SuperChatController) GetSuperChats(c *gin.Context) {
	streamID := c.Param("stream_id")
	if streamID == "" {
		utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInvalidInput, "Stream ID is required", 400))
		return
	}

	superChats, err := sc.superChatService.GetRecentSuperChats(streamID, 60) // Get superchats from last 60 minutes
	if err != nil {
		utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Failed to fetch superchats", 500))
		return
	}

	utils.RespondWithSuccess(c, 200, "Recent superchats retrieved successfully", superChats)
}

func (sc *SuperChatController) GetSuperchatsByStream(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (sc *SuperChatController) GetStreamSuperChatStats(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (sc *SuperChatController) GetTopSuperChatters(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}

func (sc *SuperChatController) GetStreamerSuperchatEarnings(c *gin.Context) {
	utils.RespondWithAPIError(c, utils.NewAPIError(utils.ErrInternalServer, "Not implemented yet", 501))
}
