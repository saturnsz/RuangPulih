package models

import "time"

type Poliklinik struct {
	ID         uint        `gorm:"primaryKey" json:"id"`
	Nama       string      `gorm:"type:varchar(100);uniqueIndex;not null" json:"nama"`
	Psikiaters []Psikiater `gorm:"foreignKey:PoliklinikID" json:"psikiaters,omitempty"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}
