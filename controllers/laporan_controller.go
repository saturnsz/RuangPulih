package controllers

import (
	"konsultasi-psikiater/config"
	"konsultasi-psikiater/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetAllLaporan(c *gin.Context) {
	role := c.GetString("user_role")
	var daftarLaporan []models.Laporan

	query := config.DB.Preload("User").Order("id desc")
	if role != "admin" {
		rawUserID, _ := c.Get("user_id")
		query = query.Where("user_id = ?", rawUserID)
	}
	query.Find(&daftarLaporan)

	c.JSON(http.StatusOK, gin.H{
		"total": len(daftarLaporan),
		"data":  daftarLaporan,
	})
}

func CreateLaporan(c *gin.Context) {
	rawUserID, exists := c.Get("user_id")
	userID, ok := rawUserID.(uint)
	if !exists || !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesi pengguna tidak valid"})
		return
	}

	var input models.LaporanInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data laporan tidak lengkap: " + err.Error()})
		return
	}

	laporanBaru := models.Laporan{
		UserID:   userID,
		Kategori: strings.TrimSpace(input.Kategori),
		Subjek:   strings.TrimSpace(input.Subjek),
		Pesan:    strings.TrimSpace(input.Pesan),
		Status:   "Menunggu Respon",
	}

	if err := config.DB.Create(&laporanBaru).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengirim laporan ke admin"})
		return
	}

	config.DB.Preload("User").First(&laporanBaru, laporanBaru.ID)
	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Pesan atau laporan berhasil dikirim ke Admin",
		"data":  laporanBaru,
	})
}

func ReplyLaporan(c *gin.Context) {
	var laporan models.Laporan
	if err := config.DB.First(&laporan, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data laporan tidak ditemukan"})
		return
	}

	var input models.BalasanLaporanInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Balasan dan status wajib diisi"})
		return
	}

	config.DB.Model(&laporan).Updates(models.Laporan{
		BalasanAdmin: strings.TrimSpace(input.BalasanAdmin),
		Status:       strings.TrimSpace(input.Status),
	})

	config.DB.Preload("User").First(&laporan, laporan.ID)
	c.JSON(http.StatusOK, gin.H{
		"pesan": "Balasan admin berhasil disimpan",
		"data":  laporan,
	})
}

func DeleteLaporan(c *gin.Context) {
	var laporan models.Laporan
	if err := config.DB.First(&laporan, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data laporan tidak ditemukan"})
		return
	}

	config.DB.Delete(&laporan)
	c.JSON(http.StatusOK, gin.H{"pesan": "Laporan berhasil dihapus"})
}

func ExportLaporanCSV(c *gin.Context) {
	if !requireAdminCSV(c) {
		return
	}

	var daftarLaporan []models.Laporan
	if err := config.DB.Preload("User").Order("id desc").Find(&daftarLaporan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data laporan"})
		return
	}

	headers := []string{"ID Tiket", "Pengirim", "Kategori", "Subjek", "Pesan", "Balasan Admin", "Status", "Waktu Kirim"}
	rows := make([][]string, 0, len(daftarLaporan))
	for _, l := range daftarLaporan {
		balasan := l.BalasanAdmin
		if balasan == "" {
			balasan = "-"
		}
		rows = append(rows, []string{
			strconv.Itoa(int(l.ID)),
			l.User.Nama,
			l.Kategori,
			l.Subjek,
			l.Pesan,
			balasan,
			l.Status,
			l.CreatedAt.Format("2006-01-02 15:04"),
		})
	}

	writeCSVResponse(c, "laporan_bantuan", headers, rows)
}
