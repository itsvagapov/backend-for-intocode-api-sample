package repository

import (
	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"gorm.io/gorm"
)

type GroupFilter struct {
	Week     *int  // фильтровать по текущей неделе, если не nil
	Finished *bool // фильтровать по «завершённым» группам, если true
}

// GroupRepository определяет контракт (интерфейс) для работы с группами
// Сервисы зависят от этого интерфейса, а не от конкретной реализации GORM
type GroupRepository interface {
	// Create создает новую группу
	Create(group *models.Group) error

	// GetByID возвращает группу по ID
	GetByID(id uint) (*models.Group, error)

	// Update сохраняет изменения группы
	Update(group *models.Group) error

	// Delete удаляет группу по ID
	Delete(id uint) error

	// List возвращает список групп с учетом фильтров
	List(filter GroupFilter) ([]models.Group, error)

	// Exists проверяет существование группы
	Exists(id uint) (bool, error)
}

type gormGroupRepository struct {
	db *gorm.DB // подключение к базе данных через GORM
}

// NewGroupRepository конструктор репозитория, скрывающий детали реализации
func NewGroupRepository(db *gorm.DB) GroupRepository {
	return &gormGroupRepository{db: db}
}

func (r *gormGroupRepository) Create(group *models.Group) error {
	if group == nil {
		// защищаемся от nil, чтобы не паниковать при обращении к полям
		return nil
	}

	// Create вставляет новую запись в таблицу groups
	return r.db.Create(group).Error
}

func (r *gormGroupRepository) GetByID(id uint) (*models.Group, error) {
	var group models.Group // сюда будет загружена найденная группа

	// First ищет запись по первичному ключу (id)
	if err := r.db.First(&group, id).Error; err != nil {
		return nil, err
	}

	return &group, nil
}

func (r *gormGroupRepository) Update(group *models.Group) error {
	if group == nil {
		// нет сущности — нет обновления
		return nil
	}

	// Save обновляет все поля структуры в базе
	return r.db.Save(group).Error
}

func (r *gormGroupRepository) Delete(id uint) error {
	// Delete удаляет запись по первичному ключу
	return r.db.Delete(&models.Group{}, id).Error
}

func (r *gormGroupRepository) List(filter GroupFilter) ([]models.Group, error) {
	var groups []models.Group // сюда будут загружены все подходящие группы

	// Начинаем строить запрос к таблице groups
	query := r.db.Model(&models.Group{})

	if filter.Week != nil {
		// WHERE current_week = ?
		query = query.Where("current_week = ?", *filter.Week)
	}

	if filter.Finished != nil && *filter.Finished {
		// Критерий «завершённости»: либо is_finished = true,
		// либо текущая неделя >= общего количества недель
		query = query.Where("is_finished = ? OR current_week >= total_weeks", true)
	}

	// Выполняем запрос и заполняем слайс groups
	if err := query.Find(&groups).Error; err != nil {
		return nil, err
	}

	return groups, nil
}

func (r *gormGroupRepository) Exists(id uint) (bool, error) {
	var count int64 // сюда сохраним количество найденных записей

	// SELECT COUNT(*) FROM groups WHERE id = ?
	err := r.db.
		Model(&models.Group{}).
		Where("id = ?", id).
		Count(&count).
		Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
