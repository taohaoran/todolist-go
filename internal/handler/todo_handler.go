package handler

import (
	"net/http"
	"strconv"

	"todolist-go/internal/dto"
	"todolist-go/internal/service"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	todoService *service.TodoService
}

func NewTodoHandler(todoService *service.TodoService) *TodoHandler {
	return &TodoHandler{todoService: todoService}
}

func (h *TodoHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")

	var req dto.CreateTodoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, err.Error()))
		return
	}

	todo, err := h.todoService.Create(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(http.StatusInternalServerError, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, dto.Created(todo))
}

func (h *TodoHandler) GetByID(c *gin.Context) {
	userID := c.GetUint("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, "invalid id"))
		return
	}

	todo, err := h.todoService.GetByID(uint(id), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(http.StatusNotFound, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.OK(todo))
}

func (h *TodoHandler) List(c *gin.Context) {
	userID := c.GetUint("userID")

	var filter dto.TodoFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, err.Error()))
		return
	}

	result, err := h.todoService.List(userID, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Error(http.StatusInternalServerError, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.OK(result))
}

func (h *TodoHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, "invalid id"))
		return
	}

	var req dto.UpdateTodoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, err.Error()))
		return
	}

	todo, err := h.todoService.Update(uint(id), userID, req)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.Error(http.StatusNotFound, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.OK(todo))
}

func (h *TodoHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(http.StatusBadRequest, "invalid id"))
		return
	}

	if err := h.todoService.Delete(uint(id), userID); err != nil {
		c.JSON(http.StatusNotFound, dto.Error(http.StatusNotFound, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.OK(nil))
}
