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

// TicketMongoRepo implements TicketRepository using MongoDB.
type TicketMongoRepo struct {
	coll *mongo.Collection
}

// NewTicketMongoRepo creates a new TicketMongoRepo.
func NewTicketMongoRepo(db *mongo.Database) *TicketMongoRepo {
	return &TicketMongoRepo{
		coll: db.Collection("tickets"),
	}
}

func (r *TicketMongoRepo) List(ctx context.Context, companyID string, filter TicketFilter) (*models.TicketListResponse, error) {
	query := bson.M{"companyId": companyID}

	if filter.Status != nil {
		query["status"] = *filter.Status
	}
	if filter.Type != nil {
		query["type"] = *filter.Type
	}
	if filter.Priority != nil {
		query["priority"] = *filter.Priority
	}
	if filter.AssignedTo != nil {
		query["assignedTo"] = *filter.AssignedTo
	}
	if filter.CreatedBy != nil {
		query["createdBy"] = *filter.CreatedBy
	}
	if filter.Tag != nil {
		query["tags"] = *filter.Tag
	}
	if filter.Search != nil && *filter.Search != "" {
		query["$text"] = bson.M{"$search": *filter.Search}
	}

	// Count total matching
	total, err := r.coll.CountDocuments(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("count tickets: %w", err)
	}

	// Build sort
	sortField := "createdAt"
	sortOrder := -1 // desc
	switch filter.Sort {
	case "created_at_asc":
		sortField = "createdAt"
		sortOrder = 1
	case "priority_desc":
		sortField = "priority"
		sortOrder = -1
	case "status":
		sortField = "status"
		sortOrder = 1
	default:
		sortField = "createdAt"
		sortOrder = -1
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	findOpts := options.Find().
		SetSort(bson.M{sortField: sortOrder}).
		SetSkip(int64(offset)).
		SetLimit(int64(limit))

	cursor, err := r.coll.Find(ctx, query, findOpts)
	if err != nil {
		return nil, fmt.Errorf("find tickets: %w", err)
	}
	defer cursor.Close(ctx)

	var tickets []models.Ticket
	if err := cursor.All(ctx, &tickets); err != nil {
		return nil, fmt.Errorf("decode tickets: %w", err)
	}

	items := make([]models.TicketListItem, len(tickets))
	for i, t := range tickets {
		items[i] = models.TicketListItem{
			ID:          t.ID,
			CompanyID:   t.CompanyID,
			Title:       t.Title,
			Description: t.Description,
			Type:        t.Type,
			Status:      t.Status,
			Priority:    t.Priority,
			CreatedBy:   t.CreatedBy,
			AssignedTo:  t.AssignedTo,
			Origin:          t.Origin,
			SourceUserID:    t.SourceUserID,
			SourceSessionID: t.SourceSessionID,
			SourceProjectID: t.SourceProjectID,
			CreatedAt:   t.CreatedAt,
		}
	}

	return &models.TicketListResponse{
		Tickets: items,
		Total:   total,
		Limit:   limit,
		Offset:  offset,
	}, nil
}

func (r *TicketMongoRepo) GetByID(ctx context.Context, id string) (*models.Ticket, error) {
	var ticket models.Ticket
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&ticket)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get ticket: %w", err)
	}
	return &ticket, nil
}

func (r *TicketMongoRepo) Create(ctx context.Context, ticket *models.Ticket) error {
	if ticket.ID == "" {
		ticket.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	ticket.CreatedAt = now
	ticket.UpdatedAt = now

	_, err := r.coll.InsertOne(ctx, ticket)
	if err != nil {
		return fmt.Errorf("insert ticket: %w", err)
	}
	return nil
}

func (r *TicketMongoRepo) Update(ctx context.Context, id string, updates map[string]any) (*models.Ticket, error) {
	updates["updatedAt"] = time.Now().UTC()

	var ticket models.Ticket
	err := r.coll.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		bson.M{"$set": updates},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&ticket)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update ticket: %w", err)
	}
	return &ticket, nil
}

func (r *TicketMongoRepo) Delete(ctx context.Context, id string) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("delete ticket: %w", err)
	}
	return nil
}

func (r *TicketMongoRepo) Stats(ctx context.Context, companyID string) (*models.TicketStats, error) {
	// Total count
	total, err := r.coll.CountDocuments(ctx, bson.M{"companyId": companyID})
	if err != nil {
		return nil, fmt.Errorf("stats total: %w", err)
	}

	// By status
	statusPipeline := bson.A{
		bson.M{"$match": bson.M{"companyId": companyID}},
		bson.M{"$group": bson.M{"_id": "$status", "count": bson.M{"$sum": 1}}},
	}
	statusCursor, err := r.coll.Aggregate(ctx, statusPipeline)
	if err != nil {
		return nil, fmt.Errorf("stats by status: %w", err)
	}
	defer statusCursor.Close(ctx)

	byStatus := make(map[string]int64)
	for statusCursor.Next(ctx) {
		var result struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		if err := statusCursor.Decode(&result); err == nil {
			byStatus[result.ID] = result.Count
		}
	}

	// By type
	typePipeline := bson.A{
		bson.M{"$match": bson.M{"companyId": companyID}},
		bson.M{"$group": bson.M{"_id": "$type", "count": bson.M{"$sum": 1}}},
	}
	typeCursor, err := r.coll.Aggregate(ctx, typePipeline)
	if err != nil {
		return nil, fmt.Errorf("stats by type: %w", err)
	}
	defer typeCursor.Close(ctx)

	byType := make(map[string]int64)
	for typeCursor.Next(ctx) {
		var result struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		if err := typeCursor.Decode(&result); err == nil {
			byType[result.ID] = result.Count
		}
	}

	// Open count
	open, err := r.coll.CountDocuments(ctx, bson.M{"companyId": companyID, "status": "open"})
	if err != nil {
		return nil, fmt.Errorf("stats open: %w", err)
	}

	return &models.TicketStats{
		Total:    total,
		ByStatus: byStatus,
		ByType:   byType,
		Open:     open,
	}, nil
}

func (r *TicketMongoRepo) CountByStatus(ctx context.Context, companyID string, status models.TicketStatus) (int64, error) {
	return r.coll.CountDocuments(ctx, bson.M{"companyId": companyID, "status": string(status)})
}

func (r *TicketMongoRepo) Exists(ctx context.Context, id string) (bool, error) {
	count, err := r.coll.CountDocuments(ctx, bson.M{"_id": id}, options.Count().SetLimit(1))
	if err != nil {
		return false, fmt.Errorf("check ticket exists: %w", err)
	}
	return count > 0, nil
}

func (r *TicketMongoRepo) GetRecent(ctx context.Context, companyID string, limit int) ([]models.TicketListItem, error) {
	cursor, err := r.coll.Find(
		ctx,
		bson.M{"companyId": companyID},
		options.Find().
			SetSort(bson.M{"createdAt": -1}).
			SetLimit(int64(limit)),
	)
	if err != nil {
		return nil, fmt.Errorf("recent tickets: %w", err)
	}
	defer cursor.Close(ctx)

	var tickets []models.Ticket
	if err := cursor.All(ctx, &tickets); err != nil {
		return nil, fmt.Errorf("decode recent tickets: %w", err)
	}

	items := make([]models.TicketListItem, len(tickets))
	for i, t := range tickets {
		items[i] = models.TicketListItem{
			ID:        t.ID,
			CompanyID: t.CompanyID,
			Title:     t.Title,
			Type:      t.Type,
			Status:    t.Status,
			Priority:  t.Priority,
			CreatedBy: t.CreatedBy,
			Origin:          t.Origin,
			SourceUserID:    t.SourceUserID,
			SourceSessionID: t.SourceSessionID,
			SourceProjectID: t.SourceProjectID,
			CreatedAt: t.CreatedAt,
		}
	}
	return items, nil
}
