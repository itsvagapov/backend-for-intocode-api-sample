package models

import (
	"time"

	"gorm.io/gorm"
)

type Payment struct {
	gorm.Model
	StudentID uint      `json:"student_id"`
	Amount    int       `json:"amount"`
	PaidAt    time.Time `json:"paid_at"`
	Method    string    `json:"method"`
	Comment   string    `json:"comment"`
}

type PaymentCreateRequest struct {
	Amount  int       `json:"amount"`
	PaidAt  time.Time `json:"paid_at"`
	Method  string    `json:"method"`
	Comment string    `json:"comment"`
}
