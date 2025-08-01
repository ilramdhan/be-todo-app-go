package handler

import (
	"net/http"
	"strconv"
	"strings"
	"todo-app/backend/internal/model"
	"todo-app/backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Inisialisasi instance validator
var validate = validator.New()

// Fungsi helper untuk memformat error validasi menjadi lebih rapi
func formatValidationErrors(err error) map[string]string {
	errors := make(map[string]string)
	for _, err := range err.(validator.ValidationErrors) {
		field := strings.ToLower(err.Field())
		switch err.Tag() {
		case "required":
			errors[field] = "Kolom ini wajib diisi."
		case "min":
			errors[field] = "Minimal harus " + err.Param() + " karakter."
		case "max":
			errors[field] = "Maksimal " + err.Param() + " karakter."
		default:
			errors[field] = "Input tidak valid."
		}
	}
	return errors
}

type TodoHandler struct {
	service service.TodoService
}

func NewTodoHandler(service service.TodoService) *TodoHandler {
	return &TodoHandler{service: service}
}

// Helper untuk mendapatkan userID (untuk sementara, nanti dari token JWT)
func getUserIDFromContext(c *gin.Context) int {
	// Untuk sekarang, kita hardcode. Di aplikasi nyata, ini akan diambil
	// dari middleware autentikasi yang memverifikasi token.
	// c.GetInt("userID")
	return 1
}

func (h *TodoHandler) GetTodos(c *gin.Context) {
	userID := getUserIDFromContext(c)
	todos, err := h.service.GetAllTodos(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data todos"})
		return
	}
	c.JSON(http.StatusOK, todos)
}

func (h *TodoHandler) GetTodoByID(c *gin.Context) {
	userID := getUserIDFromContext(c)
	id, _ := strconv.Atoi(c.Param("id"))

	todo, err := h.service.GetTodoByID(id, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, todo)
}

func (h *TodoHandler) CreateTodo(c *gin.Context) {
	var newTodo model.Todo
	if err := c.ShouldBindJSON(&newTodo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Request body tidak valid"})
		return
	}

	// Validasi struct
	if err := validate.Struct(newTodo); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": "Validasi gagal",
			"errors":  formatValidationErrors(err),
		})
		return
	}

	userID := getUserIDFromContext(c)
	newTodo.UserID = userID // Set user ID dari konteks

	createdTodo, err := h.service.CreateTodo(newTodo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat todo"})
		return
	}

	c.JSON(http.StatusCreated, createdTodo)
}

func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	userID := getUserIDFromContext(c)
	id, _ := strconv.Atoi(c.Param("id"))

	var todoToUpdate model.Todo
	if err := c.ShouldBindJSON(&todoToUpdate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Request body tidak valid"})
		return
	}

	if err := validate.Struct(todoToUpdate); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": "Validasi gagal",
			"errors":  formatValidationErrors(err),
		})
		return
	}

	updatedTodo, err := h.service.UpdateTodo(id, userID, todoToUpdate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui todo"})
		return
	}
	c.JSON(http.StatusOK, updatedTodo)
}

func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	userID := getUserIDFromContext(c)
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.service.DeleteTodo(id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus todo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Todo berhasil dihapus"})
}
