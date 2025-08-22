package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	MongoURI          string
	DBName            string
	RazorpayKeyID     string
	RazorpayKeySecret string
	JWTSecret         string
	StreamingCharge   float64
	StreamerShare     float64 // 40%
	AdminShare        float64 // 60%

	// MediaMTX Configuration
	MediaMTXRTMPPort     string
	MediaMTXRTSPPort     string
	MediaMTXHLSPort      string
	MediaMTXWebRTCPort   string
	MediaMTXAPIPort      string
	MediaMTXRecordPath   string
	MediaMTXHLSPath      string
	MediaMTXServerURL    string
	MediaMTXExternalAuth bool
}

var AppConfig *Config

func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	AppConfig = &Config{
		Port:              getEnv("PORT", "8080"),
		MongoURI:          getEnv("MONGO_URI", "mongodb://localhost:27017"),
		DBName:            getEnv("DB_NAME", "livestream_db"),
		RazorpayKeyID:     getEnv("RAZORPAY_KEY_ID", ""),
		RazorpayKeySecret: getEnv("RAZORPAY_KEY_SECRET", ""),
		JWTSecret:         getEnv("JWT_SECRET", "your-secret-key"),
		StreamingCharge:   100.0, // Fixed 100rs charge
		StreamerShare:     0.40,  // 40%
		AdminShare:        0.60,  // 60%

		// MediaMTX Configuration
		MediaMTXRTMPPort:     getEnv("MEDIAMTX_RTMP_PORT", "1935"),
		MediaMTXRTSPPort:     getEnv("MEDIAMTX_RTSP_PORT", "8554"),
		MediaMTXHLSPort:      getEnv("MEDIAMTX_HLS_PORT", "8888"),
		MediaMTXWebRTCPort:   getEnv("MEDIAMTX_WEBRTC_PORT", "8889"),
		MediaMTXAPIPort:      getEnv("MEDIAMTX_API_PORT", "9997"),
		MediaMTXRecordPath:   getEnv("MEDIAMTX_RECORD_PATH", "./recordings"),
		MediaMTXHLSPath:      getEnv("MEDIAMTX_HLS_PATH", "./hls"),
		MediaMTXServerURL:    getEnv("MEDIAMTX_SERVER_URL", "localhost"),
		MediaMTXExternalAuth: getEnv("MEDIAMTX_EXTERNAL_AUTH", "true") == "true",
	}

	if AppConfig.RazorpayKeyID == "" || AppConfig.RazorpayKeySecret == "" {
		log.Fatal("Razorpay credentials are required")
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
