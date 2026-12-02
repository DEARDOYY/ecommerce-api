package internal

import (
	"context"
	"ecommerce-api/internal/handler"
	"ecommerce-api/internal/repository"
	"ecommerce-api/internal/usecase"
	"ecommerce-api/pkg/database"
	"log"
	"os"
	"time"
)

type Handlers struct {
	Auth     *handler.AuthHandler
	Category *handler.CategoryHandler
	User     *handler.UserHandler
	Product  *handler.ProductHandler
	Cart     *handler.CartHandler
}

func InitHandlers() *Handlers {

	userCollection := database.GetCollection(os.Getenv("MONGO_DB_NAME"), "users")
	userRepo := repository.NewUserRepository(userCollection)

	authUsecase := usecase.NewAuthUsecase(userRepo)
	authHandler := handler.NewAuthHandler(authUsecase)

	userUsecase := usecase.NewUserUsecase(userRepo)
	userHandler := handler.NewUserHandler(userUsecase)

	categoryCollection := database.GetCollection(os.Getenv("MONGO_DB_NAME"), "categories")
	categoryRepo := repository.NewCategoryRepository(categoryCollection)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := categoryRepo.EnsureIndexes(ctx); err != nil {
		log.Fatalf("failed to create category indexes: %v", err)
	}

	categoryUsecase := usecase.NewCategoryUsecase(categoryRepo)
	categoryHandler := handler.NewCategoryHandler(categoryUsecase)

	productCollection := database.GetCollection(os.Getenv("MONGO_DB_NAME"), "products")
	productRepo := repository.NewProductRepository(productCollection)

	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := productRepo.EnsureIndexes(ctx); err != nil {
		log.Fatalf("failed to create product indexes: %v", err)
	}

	productUsecase := usecase.NewProductUsecase(productRepo, categoryRepo)
	productHandler := handler.NewProductHandler(productUsecase)

	cartCollection := database.GetCollection(os.Getenv("MONGO_DB_NAME"), "carts")
	cartRepo := repository.NewCartRepository(cartCollection)

	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// if err := cartRepo.EnsureIndexes(ctx); err != nil {
	// 	log.Fatalf("failed to create cart indexes: %v", err)
	// }

	cartUsecase := usecase.NewCartUsecase(cartRepo)
	cartHandler := handler.NewCartHandler(cartUsecase)

	return &Handlers{
		Auth:     authHandler,
		User:     userHandler,
		Category: categoryHandler,
		Product:  productHandler,
		Cart:     cartHandler,
	}
}
