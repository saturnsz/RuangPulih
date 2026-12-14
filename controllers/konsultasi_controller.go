package controllers

import (
	"konsultasi-psikiater/config"
	"konsultasi-psikiater/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetAllKonsultasi(c *gin.Context) {
	role := c.GetString("user_role")
	var daftarKonsultasi []models.Konsultasi

	query := config.DB.Preload("Pasien").Preload("Psikiater").Order("id desc")
	if role != "admin" {
		rawUserID, _ := c.Get("user_id")
		query = query.Where("pasien_id = ?", rawUserID)
	}
	query.Find(&daftarKonsultasi)

	c.JSON(http.StatusOK, gin.H{
		"total": len(daftarKonsultasi),
		"data":  daftarKonsultasi,
	})
}

func CreateKonsultasi(c *gin.Context) {
	rawUserID, exists := c.Get("user_id")
	pasienID, ok := rawUserID.(uint)
	if !exists || !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesi pengguna tidak valid"})
		return
	}

	var input models.KonsultasiInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data konsultasi tidak lengkap: " + err.Error()})
		return
	}

	metode := strings.TrimSpace(input.Metode)
	if metode == "" {
		metode = "Konsultasi Online"
	}

	jam := strings.TrimSpace(input.Jam)
	if jam == "" {
		jam = "09:00"
	}

	konsultasiBaru := models.Konsultasi{
		PasienID:    pasienID,
		PsikiaterID: input.PsikiaterID,
		Metode:      metode,
		Tanggal:     strings.TrimSpace(input.Tanggal),
		Jam:         jam,
		Keluhan:     strings.TrimSpace(input.Keluhan),
		Status:      "Menunggu",
	}

	if err := config.DB.Create(&konsultasiBaru).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat jadwal konsultasi"})
		return
	}

	config.DB.Preload("Pasien").Preload("Psikiater").First(&konsultasiBaru, konsultasiBaru.ID)
	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Jadwal konsultasi berhasil diajukan",
		"data":  konsultasiBaru,
	})
}

func UpdateStatusKonsultasi(c *gin.Context) {
	var konsultasi models.Konsultasi
	if err := config.DB.First(&konsultasi, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data konsultasi tidak ditemukan"})
		return
	}

	var input struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status wajib diisi"})
		return
	}

	config.DB.Model(&konsultasi).Update("status", input.Status)
	config.DB.Preload("Pasien").Preload("Psikiater").First(&konsultasi, konsultasi.ID)

	c.JSON(http.StatusOK, gin.H{
		"pesan": "Status konsultasi diperbarui",
		"data":  konsultasi,
	})
}

func ExportKonsultasiCSV(c *gin.Context) {
	if !requireAdminCSV(c) {
		return
	}

	var daftarKonsultasi []models.Konsultasi
	if err := config.DB.Preload("Pasien").Preload("Psikiater").Order("id desc").Find(&daftarKonsultasi).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data konsultasi"})
		return
	}

	headers := []string{"ID Konsultasi", "Nama Pasien", "Psikiater", "Metode", "Tanggal", "Jam", "Keluhan", "Status"}
	rows := make([][]string, 0, len(daftarKonsultasi))
	for _, k := range daftarKonsultasi {
		rows = append(rows, []string{
			strconv.Itoa(int(k.ID)),
			k.Pasien.Nama,
			k.Psikiater.Nama,
			k.Metode,
			k.Tanggal,
			k.Jam,
			k.Keluhan,
			k.Status,
		})
	}

	writeCSVResponse(c, "laporan_konsultasi", headers, rows)
}
