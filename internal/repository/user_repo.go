package repository

import (
	"context"
	"fmt"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// UserMongoRepo implements UserRepository using MongoDB (read-only, same DB).
type UserMongoRepo struct {
	coll *mongo.Collection
}

// NewUserMongoRepo creates a new UserMongoRepo.
func NewUserMongoRepo(db *mongo.Database) *UserMongoRepo {
	return &UserMongoRepo{
		coll: db.Collection("users"),
	}
}

func (r *UserMongoRepo) GetByID(ctx context.Context, id string) (*models.UserInfo, error) {
	var user models.UserInfo
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &user, nil
}

func (r *UserMongoRepo) GetByIDs(ctx context.Context, ids []string) ([]models.UserInfo, error) {
	cursor, err := r.coll.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, fmt.Errorf("get users by IDs: %w", err)
	}
	defer cursor.Close(ctx)

	var users []models.UserInfo
	if err := cursor.All(ctx, &users); err != nil {
		return nil, fmt.Errorf("decode users: %w", err)
	}
	if users == nil {
		users = []models.UserInfo{}
	}
	return users, nil
}

func (r *UserMongoRepo) GetCompanyOwners(ctx context.Context, companyID string) ([]models.UserInfo, error) {
	cursor, err := r.coll.Find(ctx, bson.M{
		"company_id": companyID,
		"role":       "owner",
	})
	if err != nil {
		return nil, fmt.Errorf("get company owners: %w", err)
	}
	defer cursor.Close(ctx)

	var users []models.UserInfo
	if err := cursor.All(ctx, &users); err != nil {
		return nil, fmt.Errorf("decode owners: %w", err)
	}
	if users == nil {
		users = []models.UserInfo{}
	}
	return users, nil
}
