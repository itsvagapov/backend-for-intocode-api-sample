package services

import (
	"errors"

	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"github.com/intocode/intocode-backend-api-sample/internal/repository"
	"gorm.io/gorm"
)

var ErrGroupNotFound = errors.New("группа не найдена")

// GroupService описывает бизнес-логику работы с группами
// Хендлеры работают с этим интерфейсом, а не с конкретной реализацией сервиса
type GroupService interface {
	// CreateGroup создает новую группу
	CreateGroup(req models.GroupCreateRequest) (*models.Group, error)

	// GetGroupByID возвращает группу по ID
	GetGroupByID(id uint) (*models.Group, error)

	// UpdateGroup частично обновляет данные группы
	UpdateGroup(id uint, req models.GroupUpdateRequest) (*models.Group, error)

	// DeleteGroup удаляет группу по ID
	DeleteGroup(id uint) error

	// ListGroups возвращает список групп с учетом фильтров
	ListGroups(filter repository.GroupFilter) ([]models.Group, error)

	// GetOfferStats возвращает статистику по офферам для группы
	GetOfferStats(groupID uint) (*models.GroupOfferStatsResponse, error)
}

type groupService struct {
	groups   repository.GroupRepository   // репозиторий групп
	students repository.StudentRepository // используется для подсчета студентов по группам
}

// NewGroupService создает новый экземпляр сервиса групп
// Репозитории передаются через параметры — это упрощает тестирование
func NewGroupService(
	groups repository.GroupRepository,
	students repository.StudentRepository,
) GroupService {
	return &groupService{
		groups:   groups,
		students: students,
	}
}

func (s *groupService) CreateGroup(req models.GroupCreateRequest) (*models.Group, error) {
	// Выполняем бизнес-валидацию перед созданием группы
	if err := s.validateGroupCreate(req); err != nil {
		return nil, err
	}

	// Собираем доменную модель группы из DTO
	group := &models.Group{
		Title:       req.Title,
		CurrentWeek: req.CurrentWeek,
		TotalWeeks:  req.TotalWeeks,
		IsFinished:  req.IsFinished,
	}

	// Передаем готовую сущность в репозиторий для сохранения
	if err := s.groups.Create(group); err != nil {
		return nil, err
	}

	return group, nil
}

func (s *groupService) GetGroupByID(id uint) (*models.Group, error) {
	group, err := s.groups.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Превращаем ошибку ORM в доменную ошибку
			return nil, ErrGroupNotFound
		}

		return nil, err
	}

	return group, nil
}

func (s *groupService) UpdateGroup(id uint, req models.GroupUpdateRequest) (*models.Group, error) {
	// Сначала находим существующую группу
	group, err := s.groups.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGroupNotFound
		}

		return nil, err
	}

	// Применяем частичные изменения к найденной группе
	s.applyGroupUpdate(group, req)

	// Сохраняем изменения в репозитории
	if err := s.groups.Update(group); err != nil {
		return nil, err
	}

	return group, nil
}

func (s *groupService) DeleteGroup(id uint) error {
	// Проверяем, что группа существует, прежде чем удалять
	if _, err := s.groups.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrGroupNotFound
		}

		return err
	}

	return s.groups.Delete(id)
}

func (s *groupService) ListGroups(filter repository.GroupFilter) ([]models.Group, error) {
	// Репозиторий применяет фильтры к запросу в БД
	return s.groups.List(filter)
}

func (s *groupService) GetOfferStats(groupID uint) (*models.GroupOfferStatsResponse, error) {
	// Сначала убеждаемся, что группа существует.
	exists, err := s.groups.Exists(groupID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrGroupNotFound
	}

	// Общее количество студентов в группе
	totalCount, err := s.students.CountByGroupID(groupID)
	if err != nil {
		return nil, err
	}

	// Количество студентов со статусом «offer»
	offerCount, err := s.students.CountByGroupIDAndStatus(groupID, models.StudyStatusOffer)
	if err != nil {
		return nil, err
	}

	var percent float64
	if totalCount > 0 {
		// Высчитываем процент офферов относительно общего количества студентов
		percent = float64(offerCount) * 100.0 / float64(totalCount)
	}

	resp := &models.GroupOfferStatsResponse{
		GroupID:      groupID,
		OfferPercent: percent,
	}

	return resp, nil
}

func (s *groupService) validateGroupCreate(req models.GroupCreateRequest) error {
	if req.Title == "" {
		return errors.New("поле title не должно быть пустым")
	}

	if req.CurrentWeek < 1 {
		return errors.New("поле current_week должно быть >= 1")
	}

	if req.TotalWeeks <= 0 {
		return errors.New("поле total_weeks должно быть > 0")
	}

	return nil
}

func (s *groupService) applyGroupUpdate(group *models.Group, req models.GroupUpdateRequest) {
	if req.Title != nil {
		group.Title = *req.Title
	}

	if req.CurrentWeek != nil {
		group.CurrentWeek = *req.CurrentWeek
	}

	if req.TotalWeeks != nil {
		group.TotalWeeks = *req.TotalWeeks
	}

	if req.IsFinished != nil {
		group.IsFinished = *req.IsFinished
	}
}
