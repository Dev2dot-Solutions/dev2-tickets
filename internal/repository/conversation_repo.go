package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/models"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ConversationMongoRepo implements ConversationRepository using MongoDB.
type ConversationMongoRepo struct {
	coll *mongo.Collection
}

// NewConversationMongoRepo creates a new ConversationMongoRepo.
func NewConversationMongoRepo(db *mongo.Database) *ConversationMongoRepo {
	return &ConversationMongoRepo{
		coll: db.Collection("ticket_conversations"),
	}
}

func (r *ConversationMongoRepo) ListByTicket(ctx context.Context, ticketID string) ([]models.TicketConversation, error) {
	cursor, err := r.coll.Find(
		ctx,
		bson.M{"ticket_id": ticketID},
		options.Find().SetSort(bson.M{"created_at": 1}),
	)
	if err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}
	defer cursor.Close(ctx)

	var conversations []models.TicketConversation
	if err := cursor.All(ctx, &conversations); err != nil {
		return nil, fmt.Errorf("decode conversations: %w", err)
	}
	if conversations == nil {
		conversations = []models.TicketConversation{}
	}
	return conversations, nil
}

func (r *ConversationMongoRepo) Create(ctx context.Context, conv *models.TicketConversation) error {
	if conv.ID == "" {
		conv.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	conv.CreatedAt = now
	conv.UpdatedAt = now

	_, err := r.coll.InsertOne(ctx, conv)
	if err != nil {
		return fmt.Errorf("insert conversation: %w", err)
	}
	return nil
}

func (r *ConversationMongoRepo) DeleteByTicket(ctx context.Context, ticketID string) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{"ticket_id": ticketID})
	if err != nil {
		return fmt.Errorf("delete conversations by ticket: %w", err)
	}
	return nil
}
