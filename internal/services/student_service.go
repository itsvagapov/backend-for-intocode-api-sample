package services

import (
	"errors"
	"strings"

	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"github.com/intocode/intocode-backend-api-sample/internal/repository"
	"gorm.io/gorm"
)

// ErrStudentNotFound сигнализирует об отсутствии студента в хранилище
// Сервис переводит gorm.ErrRecordNotFound в эту доменную ошибку
var ErrStudentNotFound = errors.New("студент не найден")

// StudentService описывает бизнес-логику работы со студентами
// Хендлеры зависят от этого интерфейса, а не от конкретной реализации
type StudentService interface {
	// CreateStudent создает нового студента с валидацией входных данных
	CreateStudent(req models.StudentCreateRequest) (*models.Student, error)

	// GetStudentByID возвращает студента по идентификатору
	GetStudentByID(id uint) (*models.Student, error)

	// UpdateStudent частично обновляет данные студента
	UpdateStudent(id uint, req models.StudentUpdateRequest) (*models.Student, error)

	// DeleteStudent удаляет студента по идентификатору
	DeleteStudent(id uint) error

	// ListStudents возвращает список студентов с учетом фильтров
	ListStudents(filter repository.StudentFilter) ([]models.Student, error)

	// ListStudentsByGroup возвращает студентов конкретной группы
	// с учетом дополнительных фильтров
	ListStudentsByGroup(groupID uint, filter repository.StudentFilter) ([]models.Student, error)
}

type studentService struct {
	students repository.StudentRepository // все операции с таблицей студентов
	groups   repository.GroupRepository   // нужен для проверки существования группы
}

// NewStudentService создает новый экземпляр сервиса студентов
// Через параметры передаются зависимости (репозитории) — удобно для тестирования
func NewStudentService(
	students repository.StudentRepository,
	groups repository.GroupRepository,
) StudentService {
	return &studentService{
		students: students,
		groups:   groups,
	}
}

func (s *studentService) CreateStudent(req models.StudentCreateRequest) (*models.Student, error) {
	// Сначала выполняем бизнес-валидацию входных данных
	if err := s.validateStudentCreate(req); err != nil {
		return nil, err
	}

	// Проверяем существование группы, чтобы не создать студента с несуществующим group_id
	exists, err := s.groups.Exists(req.GroupID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("группа с таким ID не существует")
	}

	// Собираем доменную модель студента из DTO, заодно чистим пробелы в строках
	student := &models.Student{
		FullName:      strings.TrimSpace(req.FullName),
		Email:         strings.TrimSpace(req.Email),
		Telegram:      strings.TrimSpace(req.Telegram),
		GroupID:       req.GroupID,
		TuitionTotal:  req.TuitionTotal,
		TuitionPaid:   req.TuitionPaid,
		PaymentStatus: req.PaymentStatus,
		StudyStatus:   req.StudyStatus,
	}

	// Передаем готовую сущность в репозиторий для сохранения в БД
	if err := s.students.Create(student); err != nil {
		return nil, err
	}

	return student, nil
}

func (s *studentService) GetStudentByID(id uint) (*models.Student, error) {
	student, err := s.students.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Превращаем ошибку ORM в более понятную для верхних слоев
			return nil, ErrStudentNotFound
		}

		return nil, err
	}

	return student, nil
}

func (s *studentService) UpdateStudent(id uint, req models.StudentUpdateRequest) (*models.Student, error) {
	// Сначала пытаемся найти студента
	student, err := s.students.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudentNotFound
		}

		return nil, err
	}

	// Применяем частичные изменения из DTO к доменной модели
	if err := s.applyStudentUpdate(student, req); err != nil {
		return nil, err
	}

	// Сохраняем обновленного студента в хранилище
	if err := s.students.Update(student); err != nil {
		return nil, err
	}

	return student, nil
}

func (s *studentService) DeleteStudent(id uint) error {
	// Сначала проверяем, что студент существует
	if _, err := s.students.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrStudentNotFound
		}

		return err
	}

	return s.students.Delete(id)
}

func (s *studentService) ListStudents(filter repository.StudentFilter) ([]models.Student, error) {
	// Просто прокидываем фильтры дальше в репозиторий
	return s.students.List(filter)
}

func (s *studentService) ListStudentsByGroup(
	groupID uint,
	filter repository.StudentFilter,
) ([]models.Student, error) {
	// Репозиторий сам применит фильтр по group_id и другим полям
	return s.students.ListByGroupID(groupID, filter)
}

func (s *studentService) validateStudentCreate(req models.StudentCreateRequest) error {
	// Проверяем, что у студента есть осмысленное ФИО
	if strings.TrimSpace(req.FullName) == "" {
		return errors.New("поле full_name не должно быть пустым")
	}

	// Проверяем, что статус оплаты — одно из допустимых значений
	if !isValidPaymentStatus(req.PaymentStatus) {
		return errors.New("поле payment_status должно быть одним из значений: paid, unpaid, partial")
	}

	// Проверяем, что статус обучения — одно из допустимых значений
	if !isValidStudyStatus(req.StudyStatus) {
		return errors.New("поле study_status должно быть одним из значений: learning, job_search, offer, working")
	}

	return nil
}

func (s *studentService) applyStudentUpdate(student *models.Student, req models.StudentUpdateRequest) error {
	if req.FullName != nil {
		// Если в PATCH прислали новое ФИО, не даем записать пустую строку
		trimmed := strings.TrimSpace(*req.FullName)
		if trimmed == "" {
			return errors.New("поле full_name не должно быть пустым")
		}
		student.FullName = trimmed
	}

	if req.Email != nil {
		student.Email = strings.TrimSpace(*req.Email)
	}

	if req.Telegram != nil {
		student.Telegram = strings.TrimSpace(*req.Telegram)
	}

	if req.GroupID != nil {
		// Нельзя просто так сменить группу — сначала убеждаемся, что такая группа существует
		exists, err := s.groups.Exists(*req.GroupID)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("группа с таким ID не существует")
		}

		student.GroupID = *req.GroupID
	}

	if req.TuitionTotal != nil {
		student.TuitionTotal = *req.TuitionTotal
	}

	if req.TuitionPaid != nil {
		student.TuitionPaid = *req.TuitionPaid
	}

	if req.PaymentStatus != nil {
		if !isValidPaymentStatus(*req.PaymentStatus) {
			return errors.New("поле payment_status должно быть одним из значений: paid, unpaid, partial")
		}
		student.PaymentStatus = *req.PaymentStatus
	}

	if req.StudyStatus != nil {
		if !isValidStudyStatus(*req.StudyStatus) {
			return errors.New("поле study_status должно быть одним из значений: learning, job_search, offer, working")
		}
		student.StudyStatus = *req.StudyStatus
	}

	return nil
}

func isValidPaymentStatus(status models.PaymentStatus) bool {
	// Ограничиваем допустимые значения статуса оплаты
	switch status {
	case models.PaymentStatusPaid,
		models.PaymentStatusUnpaid,
		models.PaymentStatusPartial:
		return true
	default:
		return false
	}
}

func isValidStudyStatus(status models.StudyStatus) bool {
	// Ограничиваем допустимые значения статуса обучения
	switch status {
	case models.StudyStatusLearning,
		models.StudyStatusJobSearch,
		models.StudyStatusOffer,
		models.StudyStatusWorking:
		return true
	default:
		return false
	}
}
