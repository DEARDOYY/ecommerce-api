package usecase

import (
	"ecommerce-api/internal/repository"

	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"ecommerce-api/internal/domain"
)

type CartRequest struct {
	UserID string            `json:"user_id" binding:"required"`
	Items  []CartItemRequest `json:"items" binding:"required,dive"`
}

type CartItemRequest struct {
	ProductID string  `json:"product_id" binding:"required"`
	Name      string  `json:"name" binding:"required"`
	Price     float64 `json:"price" binding:"required"`
	Quantity  int     `json:"quantity" binding:"required"`
}

type CartUsecase interface {
	CreateCart(ctx context.Context, req *CartRequest) error
}

type cartUsecase struct {
	repo repository.CartRepository
}

func NewCartUsecase(repo repository.CartRepository) CartUsecase {
	return &cartUsecase{
		repo: repo,
	}
}

func (u *cartUsecase) CreateCart(ctx context.Context, req *CartRequest) error {
	userID, err := primitive.ObjectIDFromHex(req.UserID)
	if err != nil {
		return err
	}

	cart := &domain.Cart{
		UserID: userID,
		Items:  make([]domain.CartItem, len(req.Items)),
	}

	for i, item := range req.Items {
		productID, err := primitive.ObjectIDFromHex(item.ProductID)
		if err != nil {
			return err
		}

		cart.Items[i] = domain.CartItem{
			ProductID: productID,
			Name:      item.Name,
			Price:     item.Price,
			Quantity:  item.Quantity,
		}
	}

	return u.repo.Create(context.Background(), cart)
}
