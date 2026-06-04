package services

import (
	"errors"
	"strings"

	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"github.com/intocode/intocode-backend-api-sample/internal/repository"
	"gorm.io/gorm"
)

// ErrNoteNotFound сигнализирует об отсутствии заметки в хранилище
// Используется, чтобы не прокидывать наружу gorm.ErrRecordNotFound
var ErrNoteNotFound = errors.New("заметка не найдена")

// NoteService описывает бизнес-логику работы с заметками
// Хендлеры зависят от этого интерфейса, а не от конкретной реализации
type NoteService interface {
	// CreateNote создает новую заметку с валидацией входных данных
	CreateNote(req models.NoteCreateRequest) (*models.Note, error)

	// GetNoteByID возвращает заметку по идентификатору
	GetNoteByID(id uint) (*models.Note, error)

	// UpdateNote частично обновляет заметку
	UpdateNote(id uint, req models.NoteUpdateRequest) (*models.Note, error)

	// DeleteNote удаляет заметку по идентификатору
	DeleteNote(id uint) error

	// ListStudentNotes возвращает все заметки по студенту
	ListStudentNotes(studentID uint) ([]models.Note, error)
}

type noteService struct {
	notes    repository.NoteRepository    // репозиторий заметок
	students repository.StudentRepository // нужен, чтобы проверять существование студента
}

// NewNoteService создает новый экземпляр сервиса заметок
// Репозитории передаются снаружи — это упрощает тестирование сервиса
func NewNoteService(
	notes repository.NoteRepository,
	students repository.StudentRepository,
) NoteService {
	return &noteService{
		notes:    notes,
		students: students,
	}
}

func (s *noteService) CreateNote(req models.NoteCreateRequest) (*models.Note, error) {
	// Сначала проверяем входные данные на бизнес-уровне
	if err := s.validateNoteCreate(req); err != nil {
		return nil, err
	}

	// Проверяем существование студента,
	// чтобы не создавать заметку для несуществующего student_id
	if err := s.ensureStudentExists(req.StudentID); err != nil {
		return nil, err
	}

	// Собираем доменную модель заметки из DTO
	note := &models.Note{
		StudentID: req.StudentID,
		Author:    strings.TrimSpace(req.Author),
		Text:      strings.TrimSpace(req.Text),
	}

	// Сохраняем заметку через репозиторий
	if err := s.notes.Create(note); err != nil {
		return nil, err
	}

	return note, nil
}

func (s *noteService) GetNoteByID(id uint) (*models.Note, error) {
	note, err := s.notes.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Переводим ошибку ORM в доменную ошибку
			return nil, ErrNoteNotFound
		}

		return nil, err
	}

	return note, nil
}

func (s *noteService) UpdateNote(id uint, req models.NoteUpdateRequest) (*models.Note, error) {
	// Сначала ищем существующую заметку
	note, err := s.notes.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNoteNotFound
		}

		return nil, err
	}

	// Применяем частичные изменения к заметке
	if err := s.applyNoteUpdate(note, req); err != nil {
		return nil, err
	}

	// Сохраняем обновленную заметку
	if err := s.notes.Update(note); err != nil {
		return nil, err
	}

	return note, nil
}

func (s *noteService) DeleteNote(id uint) error {
	// Проверяем, что заметка существует
	if _, err := s.notes.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNoteNotFound
		}

		return err
	}

	return s.notes.Delete(id)
}

func (s *noteService) ListStudentNotes(studentID uint) ([]models.Note, error) {
	// Нельзя выдавать заметки по несуществующему студенту — сначала проверяем его наличие
	if err := s.ensureStudentExists(studentID); err != nil {
		return nil, err
	}

	return s.notes.ListByStudentID(studentID)
}

func (s *noteService) validateNoteCreate(req models.NoteCreateRequest) error {
	// student_id должен ссылаться на валидного студента
	if req.StudentID == 0 {
		return errors.New("поле student_id должно быть больше 0")
	}

	// Текст заметки не должен быть пустым
	if strings.TrimSpace(req.Text) == "" {
		return errors.New("поле text не должно быть пустым")
	}

	return nil
}

func (s *noteService) applyNoteUpdate(note *models.Note, req models.NoteUpdateRequest) error {
	if req.Author != nil {
		// При обновлении автора просто чистим строку от лишних пробелов
		note.Author = strings.TrimSpace(*req.Author)
	}

	if req.Text != nil {
		// Нельзя обновить заметку на пустой текст
		trimmed := strings.TrimSpace(*req.Text)
		if trimmed == "" {
			return errors.New("поле text не должно быть пустым")
		}
		note.Text = trimmed
	}

	return nil
}

func (s *noteService) ensureStudentExists(studentID uint) error {
	_, err := s.students.GetByID(studentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrStudentNotFound
		}

		return err
	}

	return nil
}
