package services

import (
	"go.mongodb.org/mongo-driver/mongo"
	"live-be/config"
)

type TransactionService struct {
	transactionCollection *mongo.Collection
}

func NewTransactionService() *TransactionService {
	return &TransactionService{
		transactionCollection: config.DB.Collection("transactions"),
	}
}
