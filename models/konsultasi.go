package models

import "time"

type Konsultasi struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	PasienID    uint      `gorm:"not null" json:"pasien_id"`
	Pasien      User      `gorm:"foreignKey:PasienID" json:"pasien,omitempty"`
	PsikiaterID uint      `gorm:"not null" json:"psikiater_id"`
	Psikiater   Psikiater `gorm:"foreignKey:PsikiaterID" json:"psikiater,omitempty"`
	Metode      string    `gorm:"type:varchar(50);default:'Konsultasi Online';not null" json:"metode"`
	Tanggal     string    `gorm:"type:varchar(50);not null" json:"tanggal"`
	Jam         string    `gorm:"type:varchar(20);default:'09:00';not null" json:"jam"`
	Keluhan     string    `gorm:"type:text;not null" json:"keluhan"`
	Status      string    `gorm:"type:varchar(30);default:'Menunggu';not null" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type KonsultasiInput struct {
	PsikiaterID uint   `json:"psikiater_id" binding:"required"`
	Metode      string `json:"metode"`
	Tanggal     string `json:"tanggal" binding:"required"`
	Jam         string `json:"jam"`
	Keluhan     string `json:"keluhan" binding:"required"`
}
