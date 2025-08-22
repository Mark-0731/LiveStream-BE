package utils

import (
	"fmt"
	"live-be/config"
	"live-be/models"
)

// RevenueCalculator provides centralized revenue calculation logic
type RevenueCalculator struct{}

// RevenueSplit represents the calculated revenue split
type RevenueSplit struct {
	StreamerEarning float64
	AdminEarning    float64
	StreamerPercent float64
	AdminPercent    float64
}

// CalculateRevenueSplit calculates revenue split based on payment type
func (rc *RevenueCalculator) CalculateRevenueSplit(amount float64, paymentType models.PaymentType) *RevenueSplit {
	switch paymentType {
	case models.PaymentTypeJoiningFee:
		// Joining fee: 100% to admin, 0% to streamer
		return &RevenueSplit{
			StreamerEarning: 0,
			AdminEarning:    amount,
			StreamerPercent: 0,
			AdminPercent:    100,
		}
	case models.PaymentTypeSuperChat:
		// Super chat: configured split (default 40% streamer, 60% admin)
		streamerEarning := amount * config.AppConfig.StreamerShare
		adminEarning := amount * config.AppConfig.AdminShare
		return &RevenueSplit{
			StreamerEarning: streamerEarning,
			AdminEarning:    adminEarning,
			StreamerPercent: config.AppConfig.StreamerShare * 100,
			AdminPercent:    config.AppConfig.AdminShare * 100,
		}
	default:
		// Default case: no split (should not happen)
		return &RevenueSplit{
			StreamerEarning: 0,
			AdminEarning:    amount,
			StreamerPercent: 0,
			AdminPercent:    100,
		}
	}
}

// ValidateRevenueSplit ensures revenue split adds up to 100%
func (rc *RevenueCalculator) ValidateRevenueSplit() error {
	totalPercent := config.AppConfig.StreamerShare + config.AppConfig.AdminShare
	if totalPercent != 1.0 {
		return fmt.Errorf("revenue split configuration error: streamer share (%.2f%%) + admin share (%.2f%%) must equal 100%%",
			config.AppConfig.StreamerShare*100, config.AppConfig.AdminShare*100)
	}
	return nil
}

// GetRevenueDescription returns a description of the revenue split
func (rc *RevenueCalculator) GetRevenueDescription(split *RevenueSplit) string {
	if split.StreamerPercent == 0 {
		return fmt.Sprintf("Admin: ₹%.2f (%.0f%%)", split.AdminEarning, split.AdminPercent)
	}
	return fmt.Sprintf("Streamer: ₹%.2f (%.0f%%), Admin: ₹%.2f (%.0f%%)",
		split.StreamerEarning, split.StreamerPercent,
		split.AdminEarning, split.AdminPercent)
}

// Revenue calculator instance
var Revenue = &RevenueCalculator{}
