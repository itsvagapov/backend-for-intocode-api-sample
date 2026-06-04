package transport

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"github.com/intocode/intocode-backend-api-sample/internal/services"
)

type PaymentHandler struct {
	service services.PaymentService
}

func NewPaymentHandler(service services.PaymentService) *PaymentHandler {
	return &PaymentHandler{
		service: service,
	}
}

func (h *PaymentHandler) RegisterRoutes(r *gin.Engine) {
	students := r.Group("/students")
	{
		students.POST("/:id/payments", h.CreatePayment)
		students.GET("/:id/payments", h.ListStudentPayments)
	}
}

func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	idStr := c.Param("id")

	studentID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid student id",
		})
		return
	}

	var req models.PaymentCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	payment, err := h.service.CreatePayment(uint(studentID), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, payment)
}

func (h *PaymentHandler) ListStudentPayments(c *gin.Context) {
	idStr := c.Param("id")

	studentID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid student id",
		})
		return
	}

	payments, err := h.service.ListStudentPayments(uint(studentID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, payments)
}