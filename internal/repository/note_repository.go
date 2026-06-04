package repository

import (
	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"gorm.io/gorm"
)


type NoteRepository interface {
	// Create создает новую заметку
	Create(note *models.Note) error

	// GetByID возвращает заметку по идентификатору
	GetByID(id uint) (*models.Note, error)

	// Update сохраняет изменения сущности заметки
	Update(note *models.Note) error

	// Delete удаляет заметку по идентификатору
	Delete(id uint) error

	// ListByStudentID возвращает все заметки по студенту
	ListByStudentID(studentID uint) ([]models.Note, error)
}

type gormNoteRepository struct {
	db *gorm.DB // подключение к базе данных через GORM
}

// NewNoteRepository конструктор репозитория заметок
// Сервисы работают с интерфейсом NoteRepository и не зависят от GORM
func NewNoteRepository(db *gorm.DB) NoteRepository {
	return &gormNoteRepository{db: db}
}

func (r *gormNoteRepository) Create(note *models.Note) error {
	if note == nil {
		// защищаемся от nil-указателя
		return nil
	}

	// Create вставляет новую запись в таблицу notes
	return r.db.Create(note).Error
}

func (r *gormNoteRepository) GetByID(id uint) (*models.Note, error) {
	var note models.Note // сюда будет загружена найденная заметка

	// First ищет запись по первичному ключу (id)
	if err := r.db.First(&note, id).Error; err != nil {
		return nil, err
	}

	return &note, nil
}

func (r *gormNoteRepository) Update(note *models.Note) error {
	if note == nil {
		// нет сущности — нет обновления
		return nil
	}

	// Save обновляет все поля структуры в базе
	return r.db.Save(note).Error
}

func (r *gormNoteRepository) Delete(id uint) error {
	// Delete удаляет запись по первичному ключу
	return r.db.Delete(&models.Note{}, id).Error
}

func (r *gormNoteRepository) ListByStudentID(studentID uint) ([]models.Note, error) {
	var notes []models.Note // сюда будут загружены все заметки студента

	// Строим запрос:
	// SELECT * FROM notes WHERE student_id = ?
	err := r.db.
		Model(&models.Note{}).
		Where("student_id = ?", studentID).
		Find(&notes).
		Error
	if err != nil {
		return nil, err
	}

	return notes, nil
}
