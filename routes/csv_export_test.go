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

	for _, path := range []string{"/psikiater/export/csv", "/konsultasi/export/csv"} {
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
			"psikiater":    []models.Psikiater{},
			"polikliniks":  []models.Poliklinik{{ID: 1, Nama: "Psikiatri Umum"}, {ID: 2, Nama: "Psikiatri Anak"}},
			"konsultasis":  []models.Konsultasi{},
			"total":        int64(0),
			"nama":         "Andi",
			"spesialisasi": "Anak",
			"poliklinikID": "2",
			"userName":     "Tester",
			"userRole":     role,
			"isAdmin":      isAdmin,
		})
	})

	// Admin view must show both CSV export links and preserve filter state
	adminRec := httptest.NewRecorder()
	r.ServeHTTP(adminRec, httptest.NewRequest(http.MethodGet, "/__render-dashboard?admin=1", nil))
	if adminRec.Code != http.StatusOK {
		t.Fatalf("failed rendering admin dashboard: %d", adminRec.Code)
	}
	adminHTML := adminRec.Body.String()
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
	for _, forbidden := range []string{"/psikiater/export/csv", "/konsultasi/export/csv", "Export CSV"} {
		if strings.Contains(pasienHTML, forbidden) {
			t.Fatalf("pasien HTML should not contain %q", forbidden)
		}
	}
}
