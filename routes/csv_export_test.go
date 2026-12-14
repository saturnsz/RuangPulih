package routes

import (
	"konsultasi-psikiater/models"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func withProjectRoot(t *testing.T) {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd failed: %v", err)
	}
	root := filepath.Dir(wd)
	if err := os.Chdir(root); err != nil {
		t.Fatalf("chdir to project root failed: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(wd)
	})
}

func TestCSVExportRoutesRequireAdminRole(t *testing.T) {
	withProjectRoot(t)
	gin.SetMode(gin.TestMode)

	r := SetupRouter()
	r.GET("/__test-login-pasien", func(c *gin.Context) {
		session := sessions.Default(c)
		session.Set("user_id", uint(42))
		session.Set("user_name", "Pasien Uji")
		session.Set("user_role", "pasien")
		if err := session.Save(); err != nil {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Status(http.StatusOK)
	})

	// 1. Unauthenticated access must be rejected
	unauthPsikiater := httptest.NewRecorder()
	r.ServeHTTP(unauthPsikiater, httptest.NewRequest(http.MethodGet, "/psikiater/export/csv", nil))
	if unauthPsikiater.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /psikiater/export/csv, got %d", unauthPsikiater.Code)
	}

	unauthKonsultasi := httptest.NewRecorder()
	r.ServeHTTP(unauthKonsultasi, httptest.NewRequest(http.MethodGet, "/konsultasi/export/csv", nil))
	if unauthKonsultasi.Code != http.StatusFound || unauthKonsultasi.Header().Get("Location") != "/login" {
		t.Fatalf("expected 302 redirect to /login for unauthenticated /konsultasi/export/csv, got %d (%s)", unauthKonsultasi.Code, unauthKonsultasi.Header().Get("Location"))
	}

	// 2. Authenticated pasien role must get 403 Forbidden on both CSV endpoints
	loginRec := httptest.NewRecorder()
	r.ServeHTTP(loginRec, httptest.NewRequest(http.MethodGet, "/__test-login-pasien", nil))
	if loginRec.Code != http.StatusOK {
		t.Fatalf("test login failed with status %d", loginRec.Code)
	}
	cookies := loginRec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected session cookie to be set")
	}

	for _, path := range []string{"/psikiater/export/csv", "/konsultasi/export/csv", "/laporan/export/csv"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		for _, ck := range cookies {
			req.AddCookie(ck)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 Forbidden for pasien on %s, got %d (%s)", path, rec.Code, rec.Body.String())
		}
	}
}

func TestDashboardCSVExportVisibilityByRole(t *testing.T) {
	withProjectRoot(t)
	gin.SetMode(gin.TestMode)

	r := SetupRouter()
	r.GET("/__render-dashboard", func(c *gin.Context) {
		isAdmin := c.Query("admin") == "1"
		role := "pasien"
		if isAdmin {
			role = "admin"
		}
		c.HTML(http.StatusOK, "index.html", gin.H{
			"activeTab":      "welcome",
			"psikiater":      []models.Psikiater{},
			"semuaPsikiater": []models.Psikiater{},
			"polikliniks":    []models.Poliklinik{{ID: 1, Nama: "Psikiatri Umum"}, {ID: 2, Nama: "Psikiatri Anak"}},
			"konsultasis":    []models.Konsultasi{},
			"laporans":       []models.Laporan{},
			"total":          int64(0),
			"nama":           "Andi",
			"spesialisasi":   "Anak",
			"poliklinikID":   "2",
			"userName":       "Tester",
			"userRole":       role,
			"isAdmin":        isAdmin,
			"currentPage":    1,
			"totalPages":     1,
			"hasPrev":        false,
			"hasNext":        false,
			"prevPage":       0,
			"nextPage":       2,
		})
	})

	// Admin view must show both CSV export links and preserve filter state
	adminRec := httptest.NewRecorder()
	r.ServeHTTP(adminRec, httptest.NewRequest(http.MethodGet, "/__render-dashboard?admin=1", nil))
	if adminRec.Code != http.StatusOK {
		t.Fatalf("failed rendering admin dashboard: %d", adminRec.Code)
	}
	adminHTML := adminRec.Body.String()
	if strings.Count(adminHTML, `<main class="main-wrapper">`) != 1 {
		t.Fatalf("expected exactly one <main class=\"main-wrapper\">, got %d", strings.Count(adminHTML, `<main class="main-wrapper">`))
	}
	if !strings.Contains(adminHTML, `<section id="panel-welcome" class="feature-panel active">`) {
		t.Fatalf("expected welcome panel to have active class")
	}
	if !strings.Contains(adminHTML, `data-tab="dokter"`) {
		t.Fatalf("expected sidebar tab button for dokter")
	}
	if !strings.Contains(adminHTML, `id="btnExportPsikiater"`) {
		t.Fatalf("expected psikiater CSV export button for admin")
	}
	if !strings.Contains(adminHTML, `/psikiater/export/csv?nama=Andi&amp;poliklinik_id=2&amp;spesialisasi=Anak`) &&
		!strings.Contains(adminHTML, `/psikiater/export/csv?nama=Andi&poliklinik_id=2&spesialisasi=Anak`) {
		t.Fatalf("expected filtered psikiater CSV export URL in admin HTML, body snippet missing expected URL")
	}
	if !strings.Contains(adminHTML, `id="btnExportKonsultasi"`) || !strings.Contains(adminHTML, `href="/konsultasi/export/csv"`) {
		t.Fatalf("expected konsultasi CSV export button for admin")
	}
	if !strings.Contains(adminHTML, `id="btnExportLaporan"`) || !strings.Contains(adminHTML, `href="/laporan/export/csv"`) {
		t.Fatalf("expected laporan CSV export button for admin")
	}
	if !strings.Contains(adminHTML, `id="panel-bantuan"`) {
		t.Fatalf("expected bantuan panel in rendered dashboard")
	}
	if !strings.Contains(adminHTML, `<option value="2" selected>Psikiatri Anak</option>`) {
		t.Fatalf("expected selected poliklinik option in filter form")
	}

	// Pasien view must NOT render any CSV export controls
	pasienRec := httptest.NewRecorder()
	r.ServeHTTP(pasienRec, httptest.NewRequest(http.MethodGet, "/__render-dashboard?admin=0", nil))
	if pasienRec.Code != http.StatusOK {
		t.Fatalf("failed rendering pasien dashboard: %d", pasienRec.Code)
	}
	pasienHTML := pasienRec.Body.String()
	for _, forbidden := range []string{"/psikiater/export/csv", "/konsultasi/export/csv", "/laporan/export/csv", "Export CSV"} {
		if strings.Contains(pasienHTML, forbidden) {
			t.Fatalf("pasien HTML should not contain %q", forbidden)
		}
	}
	for _, required := range []string{`class="sidebar-toggle-btn"`, `class="sidebar-open-bar"`, `class="user-avatar"`, `id="formLaporanAdmin"`} {
		if !strings.Contains(pasienHTML, required) {
			t.Fatalf("expected dashboard HTML to contain %q", required)
		}
	}
}

func TestAuthPagesHaveThemeToggle(t *testing.T) {
	withProjectRoot(t)
	gin.SetMode(gin.TestMode)

	r := SetupRouter()
	for _, path := range []string{"/login", "/register"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 on %s, got %d", path, rec.Code)
		}
		html := rec.Body.String()
		for _, expected := range []string{`ruangpulih_theme`, `toggleAuthTheme()`, `authThemeLabel`, `[data-theme="dark"]`} {
			if !strings.Contains(html, expected) {
				t.Fatalf("expected %s to contain %q", path, expected)
			}
		}
	}
}

func TestPicturesStaticServing(t *testing.T) {
	withProjectRoot(t)
	gin.SetMode(gin.TestMode)

	r := SetupRouter()
	paths := []string{
		"/pictures/download%20(57).jpg",
		"/pictures/download%20(58).jpg",
		"/pictures/download%20(59).jpg",
		"/pictures/Stress%20Contagion%20in%20the%20Workplace_%20How%20Burnout%20Spreads%20Across%20Teams%20_%20Saffron%20%26%20Sage%20San%20Diego.jpg",
		"/pictures/%D0%AD%D1%81%D1%82%D0%B5%D1%82%D0%B8%D0%BA%D0%B0%20%D1%80%D0%B0%D0%B1%D0%BE%D1%87%D0%B5%D0%B3%D0%BE%20%D0%B4%D0%BD%D1%8F.jpg",
	}

	for _, p := range paths {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for %s, got %d", p, rec.Code)
		}
		if rec.Body.Len() == 0 {
			t.Fatalf("expected non-empty body for %s", p)
		}
	}
}
