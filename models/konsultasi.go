package models

import "time"

type Konsultasi struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	PasienID    uint      `gorm:"not null" json:"pasien_id"`
	Pasien      User      `gorm:"foreignKey:PasienID" json:"pasien,omitempty"`
	PsikiaterID uint      `gorm:"not null" json:"psikiater_id"`
	Psikiater   Psikiater `gorm:"foreignKey:PsikiaterID" json:"psikiater,omitempty"`
	Tanggal     string    `gorm:"type:varchar(50);not null" json:"tanggal"`
	Keluhan     string    `gorm:"type:text;not null" json:"keluhan"`
	Status      string    `gorm:"type:varchar(30);default:'Menunggu';not null" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type KonsultasiInput struct {
	PsikiaterID uint   `json:"psikiater_id" binding:"required"`
	Tanggal     string `json:"tanggal" binding:"required"`
	Keluhan     string `json:"keluhan" binding:"required"`
}
