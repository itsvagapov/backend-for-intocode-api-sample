package services

import (
	"errors"

	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"github.com/intocode/intocode-backend-api-sample/internal/repository"
	"gorm.io/gorm"
)

type PaymentService interface {
    CreatePayment(studentID uint, req models.PaymentCreateRequest) (*models.Payment, error)
    ListStudentPayments(studentID uint) ([]models.Payment, error)
}

type paymentService struct {
	paymentRepo repository.PaymentRepository
	studentRepo repository.StudentRepository
}

func NewPaymentService(
	paymentRepo repository.PaymentRepository,
	studentRepo repository.StudentRepository,
) PaymentService {
	return &paymentService{
		paymentRepo: paymentRepo,
		studentRepo: studentRepo,
	}
}

func (s *paymentService) CreatePayment(
	studentID uint,
	req models.PaymentCreateRequest,
) (*models.Payment, error) {

	if req.Amount <= 0 {
		return nil, errors.New("amount must be greater than zero")
	}

	switch req.Method {
	case "cash", "card", "bank_transfer":
	default:
		return nil, errors.New("invalid payment method")
	}

	student, err := s.studentRepo.GetByID(studentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("student not found")
		}
		return nil, err
	}

	payment := &models.Payment{
		StudentID: uint(studentID),
		Amount:    req.Amount,
		PaidAt:    req.PaidAt,
		Method:    req.Method,
		Comment:   req.Comment,
	}

	if err := s.paymentRepo.Create(payment); err != nil {
		return nil, err
	}

	student.TuitionPaid += req.Amount

	switch {
	case student.TuitionPaid <= 0:
		student.PaymentStatus = models.PaymentStatusUnpaid

	case student.TuitionPaid >= student.TuitionTotal:
		student.PaymentStatus = models.PaymentStatusPaid

	default:
		student.PaymentStatus = models.PaymentStatusPartial
	}

	if err := s.studentRepo.Update(student); err != nil {
		return nil, err
	}

	return payment, nil
}

func (s *paymentService) ListStudentPayments(
	studentID uint,
) ([]models.Payment, error) {

	_, err := s.studentRepo.GetByID(studentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("student not found")
		}
		return nil, err
	}

	return s.paymentRepo.ListByStudentID(studentID)
}