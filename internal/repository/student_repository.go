package repository

import (
	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"gorm.io/gorm"
)

// StudentFilter описывает доступные фильтры для выборки студентов
// Поля — указатели, чтобы понимать, какой фильтр вообще передан, а какой нет
type StudentFilter struct {
	GroupID       *uint                 // фильтровать по ID группы, если не nil
	PaymentStatus *models.PaymentStatus // фильтровать по статусу оплаты, если не nil
	StudyStatus   *models.StudyStatus   // фильтровать по статусу обучения, если не nil
}

type StudentRepository interface {
	// Create создает нового студента
	Create(student *models.Student) error

	// GetByID возвращает студента по идентификатору
	GetByID(id uint) (*models.Student, error)

	// Update сохраняет изменения сущности студента
	Update(student *models.Student) error

	// Delete удаляет студента по идентификатору
	Delete(id uint) error

	// List возвращает список студентов с учетом переданных фильтров
	List(filter StudentFilter) ([]models.Student, error)

	// ListByGroupID возвращает список студентов конкретной группы
	// с учетом дополнительных фильтров (оплата, статус обучения)
	ListByGroupID(groupID uint, filter StudentFilter) ([]models.Student, error)

	// CountByGroupID возвращает количество студентов в группе
	CountByGroupID(groupID uint) (int64, error)

	// CountByGroupIDAndStatus возвращает количество студентов в группе
	// с указанным статусом обучения
	CountByGroupIDAndStatus(groupID uint, status models.StudyStatus) (int64, error)
}

type gormStudentRepository struct {
	db *gorm.DB // подключение к базе данных через GORM
}


// NewStudentRepository конструктор, скрывающий детали реализации (gormStudentRepository)
// Сервис работает с интерфейсом StudentRepository и не зависит от конкретной ORM
func NewStudentRepository(db *gorm.DB) StudentRepository {
	return &gormStudentRepository{db: db}
}

func (r *gormStudentRepository) Create(student *models.Student) error {
	if student == nil {
		// ничего не делаем, если указатель пустой — защищаемся от паники
		return nil
	}

	// Create вставляет новую запись в таблицу students
	return r.db.Create(student).Error
}

func (r *gormStudentRepository) GetByID(id uint) (*models.Student, error) {
	var student models.Student // сюда GORM положит найденную запись

	// First пытается найти запись по первичному ключу (id)
	if err := r.db.First(&student, id).Error; err != nil {
		return nil, err
	}

	return &student, nil
}

func (r *gormStudentRepository) Update(student *models.Student) error {
	if student == nil {
		// нет сущности — нет обновления
		return nil
	}

	// Save обновляет все поля структуры в базе
	return r.db.Save(student).Error
}

func (r *gormStudentRepository) Delete(id uint) error {
	// Delete удаляет запись по первичному ключу
	return r.db.Delete(&models.Student{}, id).Error
}

func (r *gormStudentRepository) List(filter StudentFilter) ([]models.Student, error) {
	var students []models.Student // слайс, куда будут загружены все найденные студенты

	// Начинаем строить SQL-запрос к таблице students
	query := r.db.Model(&models.Student{})

	if filter.GroupID != nil {
		// WHERE group_id = ?
		query = query.Where("group_id = ?", *filter.GroupID)
	}

	if filter.PaymentStatus != nil {
		// WHERE payment_status = ?
		query = query.Where("payment_status = ?", *filter.PaymentStatus)
	}

	if filter.StudyStatus != nil {
		// WHERE study_status = ?
		query = query.Where("study_status = ?", *filter.StudyStatus)
	}

	// Выполняем запрос и заполняем слайс students
	if err := query.Find(&students).Error; err != nil {
		return nil, err
	}

	return students, nil
}

func (r *gormStudentRepository) ListByGroupID(groupID uint, filter StudentFilter) ([]models.Student, error) {
	// Принудительно задаем фильтр по группе и переиспользуем общий метод List
	filter.GroupID = &groupID
	return r.List(filter)
}

func (r *gormStudentRepository) CountByGroupID(groupID uint) (int64, error) {
	var count int64 // сюда GORM положит количество записей

	// Строим запрос:
	// SELECT COUNT(*) FROM students WHERE group_id = ?
	err := r.db.
		Model(&models.Student{}).
		Where("group_id = ?", groupID).
		Count(&count).
		Error

	return count, err
}

func (r *gormStudentRepository) CountByGroupIDAndStatus(groupID uint, status models.StudyStatus) (int64, error) {
	var count int64 // количество студентов с конкретным статусом

	// SELECT COUNT(*) FROM students WHERE group_id = ? AND study_status = ?
	err := r.db.
		Model(&models.Student{}).
		Where("group_id = ? AND study_status = ?", groupID, status).
		Count(&count).
		Error

	return count, err
}
