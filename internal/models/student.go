package models

import "gorm.io/gorm"

type PaymentStatus string

const (
	PaymentStatusPaid    PaymentStatus = "paid"
	PaymentStatusUnpaid  PaymentStatus = "unpaid"
	PaymentStatusPartial PaymentStatus = "partial"
)

type StudyStatus string

const (
	StudyStatusLearning  StudyStatus = "learning"
	StudyStatusJobSearch StudyStatus = "job_search"
	StudyStatusOffer     StudyStatus = "offer"
	StudyStatusWorking   StudyStatus = "working"
)

type Student struct {
	gorm.Model

	FullName      string        `json:"full_name" gorm:"type:varchar(255);not null"`
	Email         string        `json:"email" gorm:"type:varchar(255);not null"`
	Telegram      string        `json:"telegram" gorm:"type:varchar(255)"`
	GroupID       uint          `json:"group_id" gorm:"not null;index"`
	Group         *Group        `json:"-"`
	TuitionTotal  int           `json:"tuition_total" gorm:"not null;default:0"`
	TuitionPaid   int           `json:"tuition_paid" gorm:"not null;default:0"`
	PaymentStatus PaymentStatus `json:"payment_status" gorm:"type:varchar(16);not null;default:'unpaid'"`
	StudyStatus   StudyStatus   `json:"study_status" gorm:"type:varchar(16);not null;default:'learning'"`
	Notes         []Note        `json:"-"`
}

type StudentCreateRequest struct {
	FullName      string        `json:"full_name"`
	Email         string        `json:"email"`
	Telegram      string        `json:"telegram"`
	GroupID       uint          `json:"group_id"`
	TuitionTotal  int           `json:"tuition_total"`
	TuitionPaid   int           `json:"tuition_paid"`
	PaymentStatus PaymentStatus `json:"payment_status"`
	StudyStatus   StudyStatus   `json:"study_status"`
}

type StudentUpdateRequest struct {
	FullName      *string        `json:"full_name"`
	Email         *string        `json:"email"`
	Telegram      *string        `json:"telegram"`
	GroupID       *uint          `json:"group_id"`
	TuitionTotal  *int           `json:"tuition_total"`
	TuitionPaid   *int           `json:"tuition_paid"`
	PaymentStatus *PaymentStatus `json:"payment_status"`
	StudyStatus   *StudyStatus   `json:"study_status"`
}
