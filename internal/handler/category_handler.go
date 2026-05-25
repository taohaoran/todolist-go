package handler

import (
	"net/http"
	"strconv"

	"todolist-go/internal/dto"
	"todolist-go/internal/service"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	categoryService *service.CategoryService
}

func NewCategoryHandler(categoryService *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

func (h *CategoryHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")

	var req dto.CreateCategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, err.Error()))
		return
	}

	cat, err := h.categoryService.Create(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(http.StatusInternalServerError, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, dto.Created(cat))
}

func (h *CategoryHandler) List(c *gin.Context) {
	userID := c.GetUint("userID")

	categories, err := h.categoryService.List(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(http.StatusInternalServerError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.OK(categories))
}

func (h *CategoryHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, "invalid id"))
		return
	}

	var req dto.UpdateCategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, err.Error()))
		return
	}

	cat, err := h.categoryService.Update(uint(id), userID, req)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(http.StatusNotFound, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.OK(cat))
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, "invalid id"))
		return
	}

	if err := h.categoryService.Delete(uint(id), userID); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.OK(nil))
}
