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

// GroupHandler отвечает за HTTP-слой для работы с группами
// Здесь нет бизнес-логики — только парсинг запросов и вызовы сервиса
type GroupHandler struct {
	service services.GroupService
}

// NewGroupHandler конструктор, принимающий интерфейс сервиса групп
func NewGroupHandler(service services.GroupService) *GroupHandler {
	return &GroupHandler{service: service}
}

// RegisterRoutes регистрирует все маршруты, связанные с группами
func (h *GroupHandler) RegisterRoutes(r *gin.Engine) {
	// Группа маршрутов /groups
	groups := r.Group("/groups")
	{
		// GET /groups — список групп
		groups.GET("", h.List)
		// POST /groups — создание группы
		groups.POST("", h.Create)
		// GET /groups/:id — получение конкретной группы
		groups.GET("/:id", h.Get)
		// PATCH /groups/:id — частичное обновление группы
		groups.PATCH("/:id", h.Update)
		// DELETE /groups/:id — удаление группы
		groups.DELETE("/:id", h.Delete)
		// GET /groups/:id/stats/offer — статистика по офферам в группе
		groups.GET("/:id/stats/offer", h.GetOfferStats)
	}
}

// Create обрабатывает создание новой группы
func (h *GroupHandler) Create(c *gin.Context) {
	var req models.GroupCreateRequest

	// Парсим JSON-тело запроса в DTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Передаем данные в сервис, который выполнит валидацию и сохранение
	group, err := h.service.CreateGroup(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, group)
}

// Get возвращает группу по ID из пути
func (h *GroupHandler) Get(c *gin.Context) {
	idStr := c.Param("id")

	// Валидируем и парсим идентификатор
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор"})
		return
	}

	// Просим сервис вернуть группу
	group, err := h.service.GetGroupByID(uint(id))
	if err != nil {
		if errors.Is(err, services.ErrGroupNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, group)
}

// Update обрабатывает частичное обновление группы
func (h *GroupHandler) Update(c *gin.Context) {
	idStr := c.Param("id")

	// Парсим id из URL
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор"})
		return
	}

	var req models.GroupUpdateRequest

	// Читаем JSON-тело с изменениями
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Передаем работу по обновлению на уровень сервиса
	group, err := h.service.UpdateGroup(uint(id), req)
	if err != nil {
		if errors.Is(err, services.ErrGroupNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, group)
}

// Delete удаляет группу по ID
func (h *GroupHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")

	// Валидируем id
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор"})
		return
	}

	// Просим сервис удалить группу
	if err := h.service.DeleteGroup(uint(id)); err != nil {
		if errors.Is(err, services.ErrGroupNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Успешное удаление — без тела
	c.Status(http.StatusOK)
}

// List возвращает список групп с учетом query-параметров
func (h *GroupHandler) List(c *gin.Context) {
	var filter repository.GroupFilter

	// Читаем ?week=... — фильтр по текущей неделе
	if weekStr := c.Query("week"); weekStr != "" {
		week, err := strconv.Atoi(weekStr)
		if err == nil {
			filter.Week = &week
		}
	}

	// Читаем ?finished=true — фильтр по завершенным группам
	if finishedStr := c.Query("finished"); finishedStr == "true" {
		finished := true
		filter.Finished = &finished
	}

	// Передаем фильтр в сервис
	groups, err := h.service.ListGroups(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, groups)
}

// GetOfferStats возвращает статистику по офферам для одной группы
func (h *GroupHandler) GetOfferStats(c *gin.Context) {
	idStr := c.Param("id")

	// Парсим id группы
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный идентификатор"})
		return
	}

	// Просим сервис посчитать статистику
	stats, err := h.service.GetOfferStats(uint(id))
	if err != nil {
		if errors.Is(err, services.ErrGroupNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}
