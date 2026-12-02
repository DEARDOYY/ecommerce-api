package routes

import (
	"ecommerce-api/internal"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, h *internal.Handlers) {
	api := r.Group("/api/v1")

	AuthRoute(api, h.Auth)
	UserRoute(api, h.User)
	CategoryRoute(api, h.Category)
	ProductRoutes(api, h.Product)
	CartRoutes(api, h.Cart)

}
