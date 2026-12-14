package models

import "time"

type Laporan struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"not null" json:"user_id"`
	User         User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Kategori     string    `gorm:"type:varchar(60);not null" json:"kategori"`
	Subjek       string    `gorm:"type:varchar(150);not null" json:"subjek"`
	Pesan        string    `gorm:"type:text;not null" json:"pesan"`
	BalasanAdmin string    `gorm:"type:text" json:"balasan_admin"`
	Status       string    `gorm:"type:varchar(30);default:'Menunggu Respon';not null" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type LaporanInput struct {
	Kategori string `json:"kategori" binding:"required"`
	Subjek   string `json:"subjek" binding:"required"`
	Pesan    string `json:"pesan" binding:"required"`
}

type BalasanLaporanInput struct {
	BalasanAdmin string `json:"balasan_admin" binding:"required"`
	Status       string `json:"status" binding:"required"`
}
