package controllers

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestExportCSVHandlersRejectNonAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name    string
		role    string
		handler gin.HandlerFunc
	}{
		{name: "psikiater csv as pasien", role: "pasien", handler: ExportPsikiaterCSV},
		{name: "psikiater csv empty role", role: "", handler: ExportPsikiaterCSV},
		{name: "konsultasi csv as pasien", role: "pasien", handler: ExportKonsultasiCSV},
		{name: "konsultasi csv empty role", role: "", handler: ExportKonsultasiCSV},
		{name: "laporan csv as pasien", role: "pasien", handler: ExportLaporanCSV},
		{name: "laporan csv empty role", role: "", handler: ExportLaporanCSV},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/export/csv", nil)
			if tc.role != "" {
				c.Set("user_role", tc.role)
			}

			tc.handler(c)

			if w.Code != http.StatusForbidden {
				t.Fatalf("expected status 403, got %d (%s)", w.Code, w.Body.String())
			}
		})
	}
}

func TestWriteCSVResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/export/csv", nil)

	headers := []string{"ID", "Nama", "Catatan"}
	rows := [][]string{
		{"1", "dr. Budi, Sp.KJ", "Jadwal \"pagi\""},
		{"2", "dr. Siti", "Normal"},
	}

	writeCSVResponse(c, "laporan_test", headers, rows)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/csv; charset=utf-8" {
		t.Fatalf("unexpected Content-Type: %q", ct)
	}
	if cd := w.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment; filename=\"laporan_test_") || !strings.Contains(cd, ".csv\"") {
		t.Fatalf("unexpected Content-Disposition: %q", cd)
	}

	body := w.Body.Bytes()
	bom := []byte{0xEF, 0xBB, 0xBF}
	if !bytes.HasPrefix(body, bom) {
		t.Fatalf("expected UTF-8 BOM prefix")
	}

	records, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(body, bom))).ReadAll()
	if err != nil {
		t.Fatalf("failed parsing generated CSV: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("expected 3 CSV records, got %d", len(records))
	}
	if records[1][1] != "dr. Budi, Sp.KJ" || records[1][2] != `Jadwal "pagi"` {
		t.Fatalf("unexpected escaped CSV values: %#v", records[1])
	}
}
