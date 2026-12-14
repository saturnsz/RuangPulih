package routes

import (
	"html/template"
	"konsultasi-psikiater/controllers"
	"konsultasi-psikiater/middleware"
	"os"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	secretKey := os.Getenv("APP_KEY")
	if secretKey == "" {
		secretKey = "kunci-rahasia-konsultasi-2026"
	}
	store := cookie.NewStore([]byte(secretKey))
	r.Use(sessions.Sessions("konsultasi_session", store))

	// Daftarkan folder aset statis (CSS, JS, & Gambar)
	r.Static("/static", "./static")
	r.Static("/pictures", "./pictures")

	// Muat template utama dan seluruh file partial fitur
	tmpl := template.Must(template.ParseGlob("templates/*.html"))
	template.Must(tmpl.ParseGlob("templates/partials/*.html"))
	r.SetHTMLTemplate(tmpl)

	// 1. ROUTE PUBLIK
	r.GET("/register", controllers.ShowRegisterPage)
	r.POST("/register", controllers.ProcessRegister)
	r.GET("/login", controllers.ShowLoginPage)
	r.POST("/login", controllers.ProcessLogin)
	r.GET("/logout", controllers.Logout)

	// 2. ROUTE TERPROTEKSI (Wajib Login)
	protected := r.Group("")
	protected.Use(middleware.AuthRequired())
	{
		protected.GET("/", controllers.ShowDashboardUI)
		protected.POST("/poliklinik", middleware.AdminOnly(), controllers.CreatePoliklinik)

		psikiaterGroup := protected.Group("/psikiater")
		{
			psikiaterGroup.GET("", controllers.GetAllPsikiater)
			psikiaterGroup.GET("/export/csv", middleware.AdminOnly(), controllers.ExportPsikiaterCSV)
			psikiaterGroup.GET("/:id", controllers.GetPsikiaterByID)

			adminOnly := psikiaterGroup.Group("")
			adminOnly.Use(middleware.AdminOnly())
			{
				adminOnly.POST("", controllers.CreatePsikiater)
				adminOnly.PUT("/:id", controllers.UpdatePsikiater)
				adminOnly.DELETE("/:id", controllers.DeletePsikiater)
			}
		}

		konsultasiGroup := protected.Group("/konsultasi")
		{
			konsultasiGroup.GET("", controllers.GetAllKonsultasi)
			konsultasiGroup.GET("/export/csv", middleware.AdminOnly(), controllers.ExportKonsultasiCSV)
			konsultasiGroup.POST("", controllers.CreateKonsultasi)
			konsultasiGroup.PUT("/:id/status", middleware.AdminOnly(), controllers.UpdateStatusKonsultasi)
		}

		laporanGroup := protected.Group("/laporan")
		{
			laporanGroup.GET("", controllers.GetAllLaporan)
			laporanGroup.GET("/export/csv", middleware.AdminOnly(), controllers.ExportLaporanCSV)
			laporanGroup.POST("", controllers.CreateLaporan)
			laporanGroup.PUT("/:id/balas", middleware.AdminOnly(), controllers.ReplyLaporan)
			laporanGroup.DELETE("/:id", middleware.AdminOnly(), controllers.DeleteLaporan)
		}
	}

	return r
}
