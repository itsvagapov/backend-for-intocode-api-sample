package models

import "gorm.io/gorm"

type Group struct {
	gorm.Model

	Title       string    `json:"title" gorm:"type:varchar(255);not null"`
	CurrentWeek int       `json:"current_week" gorm:"not null;default:1"`
	TotalWeeks  int       `json:"total_weeks" gorm:"not null;default:15"`
	IsFinished  bool      `json:"is_finished" gorm:"not null;default:false"`
	Students    []Student `json:"-"`
}

type GroupCreateRequest struct {
	Title       string `json:"title"`
	CurrentWeek int    `json:"current_week"`
	TotalWeeks  int    `json:"total_weeks"`
	IsFinished  bool   `json:"is_finished"`
}

type GroupUpdateRequest struct {
	Title       *string `json:"title"`
	CurrentWeek *int    `json:"current_week"`
	TotalWeeks  *int    `json:"total_weeks"`
	IsFinished  *bool   `json:"is_finished"`
}

type GroupOfferStatsResponse struct {
	GroupID      uint    `json:"group_id"`
	OfferPercent float64 `json:"offer_percent"`
}
