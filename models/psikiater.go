package models

import "time"

type Psikiater struct {
	ID           uint        `gorm:"primaryKey" json:"id"`
	Nama         string      `gorm:"type:varchar(100);not null" json:"nama"`
	Spesialisasi string      `gorm:"type:varchar(100);not null" json:"spesialisasi"`
	Tarif        int         `gorm:"not null" json:"tarif"`
	NoWhatsApp   string      `gorm:"type:varchar(25);default:'6281200000000'" json:"no_whatsapp"`
	PoliklinikID *uint       `json:"poliklinik_id"`
	Poliklinik   *Poliklinik `gorm:"foreignKey:PoliklinikID" json:"poliklinik,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

type PsikiaterInput struct {
	Nama         string `json:"nama" binding:"required"`
	Spesialisasi string `json:"spesialisasi" binding:"required"`
	Tarif        int    `json:"tarif" binding:"required"`
	NoWhatsApp   string `json:"no_whatsapp"`
	PoliklinikID uint   `json:"poliklinik_id" binding:"required"`
}
