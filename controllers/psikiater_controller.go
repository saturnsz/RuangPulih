package controllers

import (
	"konsultasi-psikiater/config"
	"konsultasi-psikiater/models"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func buildFilteredQuery(nama string, spesialisasi string, poliklinikID string) *gorm.DB {
	query := config.DB.Preload("Poliklinik").Model(&models.Psikiater{})

	if nama != "" {
		query = query.Where("nama LIKE ?", "%"+nama+"%")
	}
	if spesialisasi != "" {
		query = query.Where("spesialisasi LIKE ?", "%"+spesialisasi+"%")
	}
	if poliklinikID != "" {
		query = query.Where("poliklinik_id = ?", poliklinikID)
	}

	return query
}

func ShowDashboardUI(c *gin.Context) {
	nama := c.Query("nama")
	spesialisasi := c.Query("spesialisasi")
	poliklinikID := c.Query("poliklinik_id")
	activeTab := c.DefaultQuery("tab", "welcome") // Default ke halaman Welcome saat baru login
	role := c.GetString("user_role")

	limit := 5
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	query := buildFilteredQuery(nama, spesialisasi, poliklinikID)

	var totalData int64
	query.Count(&totalData)

	totalPages := int(math.Ceil(float64(totalData) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	offset := (page - 1) * limit
	var daftarPsikiater []models.Psikiater
	query.Order("id asc").Limit(limit).Offset(offset).Find(&daftarPsikiater)

	// Seluruh psikiater (dengan relasi Poliklinik) untuk panel Fitur 3: Konsultasi Online
	var semuaPsikiater []models.Psikiater
	config.DB.Preload("Poliklinik").Order("nama asc").Find(&semuaPsikiater)

	var daftarPoliklinik []models.Poliklinik
	config.DB.Order("id asc").Find(&daftarPoliklinik)

	var daftarKonsultasi []models.Konsultasi
	konsultasiQuery := config.DB.Preload("Pasien").Preload("Psikiater").Order("id desc")
	if role != "admin" {
		rawUserID, _ := c.Get("user_id")
		konsultasiQuery = konsultasiQuery.Where("pasien_id = ?", rawUserID)
	}
	konsultasiQuery.Find(&daftarKonsultasi)

	var daftarLaporan []models.Laporan
	laporanQuery := config.DB.Preload("User").Order("id desc")
	if role != "admin" {
		rawUserID, _ := c.Get("user_id")
		laporanQuery = laporanQuery.Where("user_id = ?", rawUserID)
	}
	laporanQuery.Find(&daftarLaporan)

	c.HTML(http.StatusOK, "index.html", gin.H{
		"activeTab":      activeTab,
		"psikiater":      daftarPsikiater,
		"semuaPsikiater": semuaPsikiater,
		"polikliniks":    daftarPoliklinik,
		"konsultasis":    daftarKonsultasi,
		"laporans":       daftarLaporan,
		"total":          totalData,
		"nama":           nama,
		"spesialisasi":   spesialisasi,
		"poliklinikID":   poliklinikID,
		"userName":       c.GetString("user_name"),
		"userRole":       role,
		"isAdmin":        role == "admin",
		"currentPage":    page,
		"totalPages":     totalPages,
		"hasPrev":        page > 1,
		"hasNext":        page < totalPages,
		"prevPage":       page - 1,
		"nextPage":       page + 1,
	})
}

func ExportPsikiaterCSV(c *gin.Context) {
	if !requireAdminCSV(c) {
		return
	}

	nama := c.Query("nama")
	spesialisasi := c.Query("spesialisasi")
	poliklinikID := c.Query("poliklinik_id")

	var daftarPsikiater []models.Psikiater
	if err := buildFilteredQuery(nama, spesialisasi, poliklinikID).Order("id asc").Find(&daftarPsikiater).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data psikiater"})
		return
	}

	headers := []string{"ID", "Nama Psikiater", "Poliklinik", "Spesialisasi", "Tarif Konsultasi (Rp)", "Kontak WhatsApp"}
	rows := make([][]string, 0, len(daftarPsikiater))
	for _, p := range daftarPsikiater {
		namaPoli := "-"
		if p.Poliklinik != nil {
			namaPoli = p.Poliklinik.Nama
		}
		rows = append(rows, []string{
			strconv.Itoa(int(p.ID)),
			p.Nama,
			namaPoli,
			p.Spesialisasi,
			strconv.Itoa(p.Tarif),
			p.NoWhatsApp,
		})
	}

	writeCSVResponse(c, "laporan_psikiater", headers, rows)
}

func GetAllPsikiater(c *gin.Context) {
	nama := c.Query("nama")
	spesialisasi := c.Query("spesialisasi")
	poliklinikID := c.Query("poliklinik_id")

	limit := 5
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	query := buildFilteredQuery(nama, spesialisasi, poliklinikID)

	var totalData int64
	query.Count(&totalData)
	totalPages := int(math.Ceil(float64(totalData) / float64(limit)))

	offset := (page - 1) * limit
	var daftarPsikiater []models.Psikiater
	query.Order("id asc").Limit(limit).Offset(offset).Find(&daftarPsikiater)

	c.JSON(http.StatusOK, gin.H{
		"total_data":   totalData,
		"current_page": page,
		"total_pages":  totalPages,
		"per_page":     limit,
		"data":         daftarPsikiater,
	})
}

func CreatePsikiater(c *gin.Context) {
	var input models.PsikiaterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak lengkap: " + err.Error()})
		return
	}

	noWA := strings.TrimSpace(input.NoWhatsApp)
	if noWA == "" {
		noWA = "6281200000000"
	}

	poliID := input.PoliklinikID
	psikiaterBaru := models.Psikiater{
		Nama:         input.Nama,
		Spesialisasi: input.Spesialisasi,
		Tarif:        input.Tarif,
		NoWhatsApp:   noWA,
		PoliklinikID: &poliID,
	}

	if err := config.DB.Create(&psikiaterBaru).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data psikiater"})
		return
	}

	config.DB.Preload("Poliklinik").First(&psikiaterBaru, psikiaterBaru.ID)
	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Data psikiater berhasil ditambahkan",
		"data":  psikiaterBaru,
	})
}

func GetPsikiaterByID(c *gin.Context) {
	var psikiater models.Psikiater
	if err := config.DB.Preload("Poliklinik").First(&psikiater, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data psikiater tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": psikiater})
}

func UpdatePsikiater(c *gin.Context) {
	var psikiater models.Psikiater
	if err := config.DB.First(&psikiater, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data psikiater tidak ditemukan"})
		return
	}

	var input models.PsikiaterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid: " + err.Error()})
		return
	}

	noWA := strings.TrimSpace(input.NoWhatsApp)
	if noWA == "" {
		noWA = "6281200000000"
	}

	poliID := input.PoliklinikID
	config.DB.Model(&psikiater).Updates(models.Psikiater{
		Nama:         input.Nama,
		Spesialisasi: input.Spesialisasi,
		Tarif:        input.Tarif,
		NoWhatsApp:   noWA,
		PoliklinikID: &poliID,
	})

	config.DB.Preload("Poliklinik").First(&psikiater, psikiater.ID)
	c.JSON(http.StatusOK, gin.H{
		"pesan": "Data psikiater berhasil diperbarui",
		"data":  psikiater,
	})
}

func DeletePsikiater(c *gin.Context) {
	var psikiater models.Psikiater
	if err := config.DB.First(&psikiater, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data psikiater tidak ditemukan"})
		return
	}

	config.DB.Delete(&psikiater)
	c.JSON(http.StatusOK, gin.H{"pesan": "Data psikiater berhasil dihapus"})
}

func CreatePoliklinik(c *gin.Context) {
	var input struct {
		Nama string `json:"nama" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama poliklinik wajib diisi"})
		return
	}

	poli := models.Poliklinik{Nama: strings.TrimSpace(input.Nama)}
	if err := config.DB.Create(&poli).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Poliklinik sudah ada atau gagal disimpan"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"pesan": "Poliklinik berhasil ditambahkan",
		"data":  poli,
	})
}
