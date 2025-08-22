package config

import (
	"os"

	"github.com/razorpay/razorpay-go"
)

var RazorpayClient *razorpay.Client

func InitRazorpay() {
	keyID := os.Getenv("RAZORPAY_KEY_ID")
	keySecret := os.Getenv("RAZORPAY_KEY_SECRET")

	if keyID == "" || keySecret == "" {
		panic("Razorpay credentials not found in environment variables")
	}

	RazorpayClient = razorpay.NewClient(keyID, keySecret)
}
