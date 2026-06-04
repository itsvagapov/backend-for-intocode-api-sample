package repository

import (
	"github.com/intocode/intocode-backend-api-sample/internal/models"
	"gorm.io/gorm"
)

type PaymentRepository interface {
	Create(payment *models.Payment) error

	GetByID(id uint) (*models.Payment, error)

	Update(payment *models.Payment) error

	Delete(id uint) error

	ListByStudentID(studentID uint) ([]models.Payment, error)
}

type gormPaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &gormPaymentRepository{db: db}
}

func (r *gormPaymentRepository) Create(payment *models.Payment) error {
	if payment == nil {
		return nil
	}

	return r.db.Create(payment).Error
}

func (r *gormPaymentRepository) GetByID(id uint) (*models.Payment, error) {
	var payment models.Payment

	if err := r.db.First(&payment, id).Error; err != nil {
		return nil, err
	}

	return &payment, nil
}

func (r *gormPaymentRepository) Update(payment *models.Payment) error {
	if payment == nil {
		return nil
	}

	return r.db.Save(payment).Error
}

func (r *gormPaymentRepository) Delete(id uint) error {
	return r.db.Delete(&models.Payment{}, id).Error
}

func (r *gormPaymentRepository) ListByStudentID(studentID uint) ([]models.Payment, error) {
	var payments []models.Payment

	err := r.db.
		Model(&models.Payment{}).
		Where("student_id = ?", studentID).
		Find(&payments).
		Error
	if err != nil {
		return nil, err
	}

	return payments, nil
}
