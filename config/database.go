package config

import (
	"fmt"
	"konsultasi-psikiater/models"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Peringatan: File .env tidak ditemukan, menggunakan environment sistem.")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Gagal terhubung ke database XAMPP: " + err.Error())
	}

	// Urutan penting: Parent table dimigrasi sebelum child table
	database.AutoMigrate(
		&models.Poliklinik{},
		&models.Psikiater{},
		&models.User{},
		&models.Konsultasi{},
		&models.Laporan{},
	)
	DB = database

	// 1. Seeder otomatis 4 Poliklinik awal
	var poliCount int64
	DB.Model(&models.Poliklinik{}).Count(&poliCount)
	if poliCount == 0 {
		defaultPolis := []models.Poliklinik{
			{Nama: "Psikiatri Umum"},
			{Nama: "Psikiatri Anak & Remaja"},
			{Nama: "Psikiatri Geriatri"},
			{Nama: "Adiksi & Rehabilitasi"},
		}
		DB.Create(&defaultPolis)
	}

	// Hubungkan data psikiater lama yang belum memiliki poliklinik ke poliklinik pertama
	var firstPoli models.Poliklinik
	if err := DB.Order("id asc").First(&firstPoli).Error; err == nil {
		DB.Model(&models.Psikiater{}).Where("poliklinik_id IS NULL").Update("poliklinik_id", firstPoli.ID)
	}

	// 2. Seeder otomatis akun Admin klinik
	var userCount int64
	DB.Model(&models.User{}).Count(&userCount)
	if userCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		DB.Create(&models.User{
			Nama:     "Admin Klinik Psikiatri",
			Email:    "admin@gmail.com",
			Password: string(hashedPassword),
			Role:     "admin",
		})
	} else {
		DB.Model(&models.User{}).Where("email = ?", "admin@gmail.com").Update("role", "admin")
	}
}
