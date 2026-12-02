package handler

import (
	"ecommerce-api/internal/usecase"
	"ecommerce-api/pkg/response"

	"net/http"

	"github.com/gin-gonic/gin"
)

type CartHandler struct {
	usecase usecase.CartUsecase
}

func NewCartHandler(usecase usecase.CartUsecase) *CartHandler {
	return &CartHandler{
		usecase: usecase,
	}
}

func (h *CartHandler) CreateCart(c *gin.Context) {
	var req usecase.CartRequest
	if !bindJSON(c, &req) {
		return
	}

	err := h.usecase.CreateCart(c.Request.Context(), &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, response.ErrCodeInternal, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Cart created successfully")

}
