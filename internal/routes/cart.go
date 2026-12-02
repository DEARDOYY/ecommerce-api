package routes

import (
	"ecommerce-api/internal/handler"

	"ecommerce-api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func CartRoutes(rg *gin.RouterGroup, h *handler.CartHandler) {
	cart := rg.Group("/carts", middleware.AuthRequired())
	{
		cart.POST("", h.CreateCart)

	}
}
