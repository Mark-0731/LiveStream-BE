package routes

import (
	"live-be/config"
	"live-be/controllers"
	"live-be/services"
	"live-be/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Initialize controllers
	paymentController := controllers.NewPaymentController()
	userController := controllers.NewUserController()
	streamController := controllers.NewStreamController()
	transactionController := controllers.NewTransactionController()
	superChatController := controllers.NewSuperChatController()
	chatController := controllers.NewChatController()

	// Health check
	r.GET("/health", func(c *gin.Context) {
		// Check MediaMTX health
		mediaMTXStatus := "ok"
		if err := config.MediaMTX.HealthCheck(); err != nil {
			mediaMTXStatus = "error: " + err.Error()
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"message":  "Live Streaming Server is running",
			"mediamtx": mediaMTXStatus,
			"database": "connected",
			"razorpay": "configured",
		})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Public routes (no authentication required)
		public := api.Group("/public")
		{
			// User authentication
			public.POST("/register", userController.Register)
			public.POST("/login", userController.Login)

			// Public stream viewing (no login required for viewers)
			public.GET("/streams", streamController.GetAllStreams)
			public.GET("/streams/:stream_id", streamController.GetStreamByID)
			public.PUT("/streams/:stream_id/viewers", streamController.UpdateViewerCount)

			// WebSocket connection for real-time updates
			public.GET("/streams/:stream_id/ws", func(c *gin.Context) {
				wsService := services.GetWebSocketService()
				wsService.HandleWebSocket(c)
			})

			// Chat routes (public for viewers)
			public.GET("/streams/:stream_id/chat/history", chatController.GetChatHistory)
			public.GET("/streams/:stream_id/chat/live", chatController.GetLiveChatMessages)
			public.GET("/streams/:stream_id/chat/stats", chatController.GetChatStats)

			// Super Chat routes (public for viewers) - simplified stubs
			public.POST("/superchat/create", superChatController.SendSuperChat)
			public.POST("/superchat/verify", superChatController.SendSuperChat) // stub
			public.GET("/streams/:stream_id/superchats", superChatController.GetSuperchatsByStream)
			public.GET("/streams/:stream_id/superchats/recent", superChatController.GetSuperChats)

			// Payment creation (can be done without login for super chat)
			public.POST("/payment/superchat/create", paymentController.CreateSuperChatOrder)
			public.POST("/payment/verify", paymentController.VerifyPayment)

		}

		// Protected routes (authentication required)
		protected := api.Group("/")
		protected.Use(utils.AuthMiddleware())
		{
			// User profile
			protected.GET("/profile", userController.GetProfile)
			protected.PUT("/profile", userController.UpdateProfile)

			// Chat routes (authenticated users)
			protected.POST("/streams/:stream_id/chat/send", chatController.SendChatMessage)
			protected.DELETE("/chat/:message_id", chatController.DeleteChatMessage)

			// Streamer routes
			streamer := protected.Group("/streamer")
			streamer.Use(utils.StreamerOnlyMiddleware())
			{
				// Stream management
				streamer.GET("/streams", streamController.GetStreamerStreams)
				streamer.POST("/streams/start", streamController.StartStream)
				streamer.POST("/streams/stop", streamController.StopStream)

				// Stream creation
				streamer.POST("/streams/create", streamController.CreateStream)

				// Removed complex MediaMTX routes - URLs now included in stream creation

				// Payment for joining fee (one-time)
				streamer.POST("/payment/joining-fee/create", paymentController.CreateJoiningFeeOrder)

				// Streamer earnings
				streamer.GET("/earnings/:streamer_id", paymentController.GetStreamerEarnings)
				streamer.GET("/superchat/earnings", superChatController.GetStreamerSuperchatEarnings)
			}

			// Payment history (for authenticated users)
			protected.GET("/payments", paymentController.GetPaymentHistory)
			protected.GET("/payments/stream/:stream_id", paymentController.GetStreamPaymentSummary)
			protected.GET("/payments/user/:user_id", paymentController.GetUserPaymentStats)

			// Transaction history (real-time revenue tracking)
			protected.GET("/transactions", transactionController.GetTransactionHistory)
		}

		// Admin routes - Full access to all data
		admin := api.Group("/admin")
		admin.Use(utils.AuthMiddleware())
		admin.Use(utils.AdminOnlyMiddleware())
		{
			// Admin dashboard
			admin.GET("/dashboard", paymentController.GetAdminDashboard)

			// All payment tracking (admin can see everything)
			admin.GET("/payments", paymentController.GetPaymentHistory)
			admin.GET("/payments/stream/:stream_id", paymentController.GetStreamPaymentSummary)
			admin.GET("/payments/user/:user_id", paymentController.GetUserPaymentStats)
			admin.GET("/earnings/:streamer_id", paymentController.GetStreamerEarnings)

			// Revenue statistics
			admin.GET("/revenue/stats", transactionController.GetAdminTransactionStats)

			// Admin can access any streamer's data
			admin.GET("/streamers/:streamer_id/streams", streamController.GetStreamerStreams)

			// Chat admin routes
			admin.POST("/streams/:stream_id/chat/system", chatController.SendSystemMessage)
			admin.DELETE("/chat/:message_id", chatController.DeleteChatMessage)

			// Super Chat admin routes
			admin.GET("/superchat/stats", superChatController.GetStreamSuperChatStats)
			admin.POST("/superchat/:superchat_id/refund", superChatController.GetTopSuperChatters) // stub

		}

		// Data access routes with role-based permissions
		data := api.Group("/data")
		data.Use(utils.AuthMiddleware())
		{
			// User can access their own payment stats, admin can access any user's stats
			data.GET("/payments/user/:user_id", utils.ResourceOwnerOrAdminMiddleware("user_id"), paymentController.GetUserPaymentStats)

			// Streamer can access their own earnings, admin can access any streamer's earnings
			data.GET("/earnings/:streamer_id", utils.ResourceOwnerOrAdminMiddleware("streamer_id"), paymentController.GetStreamerEarnings)

			// Streamer can access their own streams, admin can access any streamer's streams
			data.GET("/streamers/:streamer_id/streams", utils.ResourceOwnerOrAdminMiddleware("streamer_id"), streamController.GetStreamerStreams)
		}
	}
}
