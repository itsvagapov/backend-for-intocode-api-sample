package models

import "gorm.io/gorm"

type Note struct {
	gorm.Model

	StudentID uint     `json:"student_id" gorm:"not null;index"`
	Student   *Student `json:"-"`
	Author    string   `json:"author" gorm:"type:varchar(255);not null"`
	Text      string   `json:"text" gorm:"type:text;not null"`
}

type NoteCreateRequest struct {
	StudentID uint   `json:"student_id"`
	Author    string `json:"author"`
	Text      string `json:"text"`
}

type NoteUpdateRequest struct {
	Author *string `json:"author"`
	Text   *string `json:"text"`
}
