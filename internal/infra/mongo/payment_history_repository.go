package mongo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"paymentgrpc/internal/domain"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const paymentHistoryCollection = "payment_history"

type PaymentHistoryRepository struct {
	collection *mongo.Collection
}

type paymentHistoryDocument struct {
	ID        string    `bson:"_id"`
	PaymentID string    `bson:"payment_id"`
	Event     string    `bson:"event"`
	Status    string    `bson:"status"`
	CreatedAt time.Time `bson:"created_at"`
}

func NewPaymentHistoryRepository(
	database *mongo.Database,
) (*PaymentHistoryRepository, error) {
	if database == nil {
		return nil, errors.New("mongo database is nil")
	}

	return &PaymentHistoryRepository{
		collection: database.Collection(paymentHistoryCollection),
	}, nil
}

func (r *PaymentHistoryRepository) Create(
	ctx context.Context,
	history *domain.PaymentHistory,
) error {
	if history == nil {
		return errors.New("payment history is nil")
	}

	document := toPaymentHistoryDocument(history)

	_, err := r.collection.InsertOne(ctx, document)
	if err != nil {
		return fmt.Errorf("create payment history: %w", err)
	}

	return nil
}

func (r *PaymentHistoryRepository) FindByPaymentID(
	ctx context.Context,
	paymentID string,
) ([]*domain.PaymentHistory, error) {
	filter := bson.D{
		{Key: "payment_id", Value: paymentID},
	}

	opts := options.Find().SetSort(
		bson.D{
			{Key: "created_at", Value: 1},
			{Key: "_id", Value: 1},
		},
	)

	cursor, err := r.collection.Find(
		ctx,
		filter,
		opts,
	)
	if err != nil {
		return nil, fmt.Errorf("find payment history: %w", err)
	}

	defer cursor.Close(ctx)

	var documents []paymentHistoryDocument

	if err := cursor.All(ctx, &documents); err != nil {
		return nil, fmt.Errorf("decode payment history: %w", err)
	}

	history := make(
		[]*domain.PaymentHistory,
		0,
		len(documents),
	)

	for _, document := range documents {
		history = append(
			history,
			toPaymentHistoryDomain(&document),
		)
	}

	return history, nil
}

func toPaymentHistoryDocument(
	history *domain.PaymentHistory,
) paymentHistoryDocument {
	return paymentHistoryDocument{
		ID:        history.ID,
		PaymentID: history.PaymentID,
		Event:     history.Event,
		Status:    string(history.Status),
		CreatedAt: history.CreatedAt,
	}
}

func toPaymentHistoryDomain(
	document *paymentHistoryDocument,
) *domain.PaymentHistory {
	return &domain.PaymentHistory{
		ID:        document.ID,
		PaymentID: document.PaymentID,
		Event:     document.Event,
		Status:    domain.PaymentStatus(document.Status),
		CreatedAt: document.CreatedAt,
	}
}
