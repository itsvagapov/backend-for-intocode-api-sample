package transport

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"github.com/intocode/intocode-backend-api-sample/internal/services"
)

// NoteHandler отвечает за HTTP-слой для работы с заметками
// В нем только разбор запросов и вызовы методов NoteService
type NoteHandler struct {
	service services.NoteService
}

// NewNoteHandler конструктор, принимающий интерфейс NoteService
func NewNoteHandler(service services.NoteService) *NoteHandler {
	return &NoteHandler{service: service}
}

// RegisterRoutes регистрирует маршруты, связанные с заметками
func (h *NoteHandler) RegisterRoutes(r *gin.Engine) {
	// Группа маршрутов /notes
	notes := r.Group("/notes")
	{
		// POST /notes — создание заметки
		notes.POST("", h.Create)
		// GET /notes/:id — получение заметки по ID
		notes.GET("/:id", h.Get)
		// PATCH /notes/:id — частичное обновление заметки
		notes.PATCH("/:id", h.Update)
		// DELETE /notes/:id — удаление заметки
		notes.DELETE("/:id", h.Delete)
	}

	// GET /students/:id/notes — список заметок по студенту
	r.GET("/students/:id/notes", h.ListByStudent)
}

// Create обрабатывает создание новой заметки
func (h *NoteHandler) Create(c *gin.Context) {
	var req models.NoteCreateRequest

	// Парсим JSON-тело запроса
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Передаем данные в сервис, где выполняется бизнес-валидация и сохранение
	note, err := h.service.CreateNote(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, note)
}

// Get возвращает заметку по ID
func (h *NoteHandler) Get(c *gin.Context) {
	idStr := c.Param("id")

	// Валидируем идентификатор заметки
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор"})
		return
	}

	// Просим сервис найти заметку
	note, err := h.service.GetNoteByID(uint(id))
	if err != nil {
		if errors.Is(err, services.ErrNoteNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, note)
}

// Update обрабатывает частичное обновление заметки
func (h *NoteHandler) Update(c *gin.Context) {
	idStr := c.Param("id")

	// Парсим ID заметки из URL
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор"})
		return
	}

	var req models.NoteUpdateRequest

	// Читаем JSON-тело с частичными изменениями
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Передаем обновление на уровень сервиса
	note, err := h.service.UpdateNote(uint(id), req)
	if err != nil {
		if errors.Is(err, services.ErrNoteNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, note)
}

// Delete удаляет заметку по ID
func (h *NoteHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")

	// Валидируем идентификатор
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор"})
		return
	}

	// Просим сервис удалить заметку
	if err := h.service.DeleteNote(uint(id)); err != nil {
		if errors.Is(err, services.ErrNoteNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Успешное удаление — только статус
	c.Status(http.StatusOK)
}

// ListByStudent возвращает все заметки по конкретному студенту
func (h *NoteHandler) ListByStudent(c *gin.Context) {
	idStr := c.Param("id")

	// Парсим идентификатор студента
	studentID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор студента"})
		return
	}

	// Просим сервис вернуть заметки этого студента
	notes, err := h.service.ListStudentNotes(uint(studentID))
	if err != nil {
		if errors.Is(err, services.ErrStudentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, notes)
}
