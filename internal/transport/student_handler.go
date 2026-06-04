package transport

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"github.com/intocode/intocode-backend-api-sample/internal/repository"
	"github.com/intocode/intocode-backend-api-sample/internal/services"
)

// StudentHandler отвечает за HTTP-слой для работы со студентами
// Он не содержит бизнес-логики, а только:
//   - разбирает запрос (параметры, тело);
//   - вызывает методы сервиса;
//   - формирует HTTP-ответ.
type StudentHandler struct {
	service services.StudentService
}

// NewStudentHandler конструктор, который принимает интерфейс сервиса
// Это упрощает тестирование и не привязывает хендлер к конкретной реализации
func NewStudentHandler(service services.StudentService) *StudentHandler {
	return &StudentHandler{service: service}
}

// RegisterRoutes регистрирует все маршруты, связанные со студентами
func (h *StudentHandler) RegisterRoutes(r *gin.Engine) {
	// Группа маршрутов /students
	students := r.Group("/students")
	{
		// GET /students — список студентов с фильтрами
		students.GET("", h.List)
		// POST /students — создание студента
		students.POST("", h.Create)
		// GET /students/:id — получение одного студента
		students.GET("/:id", h.Get)
		// PATCH /students/:id — частичное обновление
		students.PATCH("/:id", h.Update)
		// DELETE /students/:id — удаление
		students.DELETE("/:id", h.Delete)
	}

	// GET /groups/:id/students — список студентов конкретной группы
	r.GET("/groups/:id/students", h.ListByGroup)
}

// Create обрабатывает создание студента
func (h *StudentHandler) Create(c *gin.Context) {
	var req models.StudentCreateRequest

	// Пытаемся распарсить JSON-тело запроса в структуру
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Передаем данные на уровень сервиса, где уже выполняется бизнес-валидация
	student, err := h.service.CreateStudent(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Возвращаем созданного студента и статус 201
	c.JSON(http.StatusCreated, student)
}

// Get возвращает одного студента по ID из пути
func (h *StudentHandler) Get(c *gin.Context) {
	idStr := c.Param("id")

	// Пробуем превратить id из строки в число
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор"})
		return
	}

	// Просим сервис найти студента
	student, err := h.service.GetStudentByID(uint(id))
	if err != nil {
		if errors.Is(err, services.ErrStudentNotFound) {
			// Если студент не найден — отдаем 404
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		// Любая другая ошибка — это уже проблема сервера/БД
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, student)
}

// Update обрабатывает частичное обновление студента
func (h *StudentHandler) Update(c *gin.Context) {
	idStr := c.Param("id")

	// Сначала валидируем и парсим id из URL
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор"})
		return
	}

	var req models.StudentUpdateRequest

	// Далее пытаемся прочитать JSON-тело запроса
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Вызываем бизнес-логику обновления в сервисе
	student, err := h.service.UpdateStudent(uint(id), req)
	if err != nil {
		if errors.Is(err, services.ErrStudentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		// Ошибки валидации и прочие бизнес-ошибки считаем 400
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, student)
}

// Delete удаляет студента по ID
func (h *StudentHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")

	// Валидируем id из пути
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор"})
		return
	}

	// Просим сервис удалить студента
	if err := h.service.DeleteStudent(uint(id)); err != nil {
		if errors.Is(err, services.ErrStudentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Если все хорошо — возвращаем только статус 200 без тела
	c.Status(http.StatusOK)
}

// List возвращает список студентов с учетом query-параметров
func (h *StudentHandler) List(c *gin.Context) {
	var filter repository.StudentFilter

	// Пытаемся прочитать параметр ?group_id=...
	if groupIDStr := c.Query("group_id"); groupIDStr != "" {
		groupID, err := strconv.ParseUint(groupIDStr, 10, 64)
		if err == nil {
			// Если парсинг удался — добавляем фильтр по группе
			id := uint(groupID)
			filter.GroupID = &id
		}
	}

	// Параметр ?payment_status=...
	if paymentStatus := c.Query("payment_status"); paymentStatus != "" {
		status := models.PaymentStatus(paymentStatus)
		filter.PaymentStatus = &status
	}

	// Параметр ?study_status=...
	if studyStatus := c.Query("study_status"); studyStatus != "" {
		status := models.StudyStatus(studyStatus)
		filter.StudyStatus = &status
	}

	// Передаем собранный фильтр в сервис
	students, err := h.service.ListStudents(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, students)
}

// ListByGroup возвращает студентов по конкретной группе
func (h *StudentHandler) ListByGroup(c *gin.Context) {
	idStr := c.Param("id")

	// Валидируем id группы из пути
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор группы"})
		return
	}

	var filter repository.StudentFilter

	// Читаем дополнительные фильтры из query-параметров
	if paymentStatus := c.Query("payment_status"); paymentStatus != "" {
		status := models.PaymentStatus(paymentStatus)
		filter.PaymentStatus = &status
	}

	if studyStatus := c.Query("study_status"); studyStatus != "" {
		status := models.StudyStatus(studyStatus)
		filter.StudyStatus = &status
	}

	// Просим сервис вернуть студентов по группе и фильтрам
	students, err := h.service.ListStudentsByGroup(uint(id), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, students)
}
