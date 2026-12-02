package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"

	"ecommerce-api/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CartRepository interface {
	Create(ctx context.Context, cart *domain.Cart) error
}

type cartRepository struct {
	collection *mongo.Collection
}

func NewCartRepository(collection *mongo.Collection) CartRepository {
	return &cartRepository{
		collection: collection,
	}
}

func (r *cartRepository) Create(ctx context.Context, cart *domain.Cart) error {
	result, err := r.collection.InsertOne(ctx, cart)
	if err != nil {
		return err
	}

	cart.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}
