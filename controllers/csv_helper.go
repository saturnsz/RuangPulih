package controllers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// requireAdminCSV ensures CSV export handlers only run for users with the admin role.
func requireAdminCSV(c *gin.Context) bool {
	if c.GetString("user_role") != "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Akses terlarang (403): Hanya Admin klinik yang diizinkan mengunduh laporan CSV.",
		})
		return false
	}
	return true
}

// writeCSVResponse writes headers and rows with a UTF-8 BOM and sends a downloadable CSV file.
func writeCSVResponse(c *gin.Context, filePrefix string, headers []string, rows [][]string) {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM untuk kompatibilitas Excel

	writer := csv.NewWriter(&buf)
	if err := writer.Write(headers); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat header CSV"})
		return
	}

	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menulis data CSV"})
			return
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses file CSV"})
		return
	}

	namaFile := fmt.Sprintf("%s_%s.csv", filePrefix, time.Now().Format("2006-01-02"))
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", namaFile))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
}
