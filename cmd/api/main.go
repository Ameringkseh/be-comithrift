// @title                      COMITHRIFT Backend API
// @version                    1.0
// @description                REST API Backend untuk Platform Pemasaran Pakaian Bekas & Donasi Tebar Cinta (COMITHRIFT).
// @contact.name               Rafli Mochamad Ramadhan (Backend Developer)
// @license.name               MIT
// @host                       localhost:8080
// @BasePath                   /
// @securityDefinitions.apikey BearerAuth
// @in                         header
// @name                       Authorization
// @description                Masukkan token JWT dengan format 'Bearer <token>'
package main

import (
	"log"
	"strings"

	_ "be-comithrift/docs"
	"be-comithrift/internal/config"
	"be-comithrift/internal/db"
	"be-comithrift/internal/handlers"
	"be-comithrift/internal/middleware"
	"be-comithrift/internal/models"
	"be-comithrift/internal/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
)

func main() {
	cfg := config.LoadConfig()

	// Inisialisasi koneksi DB (jangan crash jika belum dikonfigurasi saat dev lokal)
	gormDB, err := db.InitDB(cfg.DatabaseURL, cfg.Env)
	if err != nil {
		log.Printf("Peringatan inisialisasi DB: %v\n", err)
	} else {
		// Jalankan AutoMigrate. Jika gagal, hentikan startup untuk mencegah error berantai pada seed
		if err := db.AutoMigrate(gormDB); err != nil {
			log.Fatalf("Gagal menjalankan migrasi database: %v", err)
		}
		if cfg.Env == "development" {
			if err := db.SeedData(gormDB); err != nil {
				log.Printf("Peringatan seed DB: %v\n", err)
			}
		}
	}

	app := fiber.New(fiber.Config{
		AppName: "COMITHRIFT Backend API",
	})

	app.Use(recover.New())
	app.Use(logger.New())
	corsOrigins := strings.TrimSpace(cfg.CORSAllowedOrigins)
	if cfg.Env == "production" {
		if corsOrigins == "" || corsOrigins == "*" {
			log.Fatalf("Konfigurasi tidak aman: CORS_ALLOWED_ORIGINS wajib diisi domain resmi (bukan '*' atau kosong) pada mode production")
		}
	} else if corsOrigins == "" {
		corsOrigins = "http://localhost:5173,http://127.0.0.1:5500,http://localhost:5500"
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins: corsOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PATCH, DELETE, OPTIONS",
	}))

	// Endpoint Health-check (Fase 0.3)
	app.Get("/healthz", handlers.HealthCheckHandler)

	// Swagger UI Documentation
	app.Get("/swagger/*", swagger.HandlerDefault)

	// Inisialisasi Service & Handler
	midtransService := services.NewMidtransService(cfg.MidtransServerKey, cfg.MidtransIsProduction)

	produkService := services.NewProdukService(gormDB)
	produkHandler := handlers.NewProdukHandler(produkService)

	pesananService := services.NewPesananService(gormDB, midtransService)
	pesananHandler := handlers.NewPesananHandler(pesananService)

	donasiService := services.NewDonasiService(gormDB)
	donasiHandler := handlers.NewDonasiHandler(donasiService)

	rekapService := services.NewRekapService(gormDB)
	rekapHandler := handlers.NewRekapHandler(rekapService)

	midtransHandler := handlers.NewMidtransHandler(midtransService, pesananService)

	// Route Publik (Tabel 3.7 & Task 3.1, 3.2, 4.1, 4.4, 6.5)
	api := app.Group("/api")
	api.Get("/produk", produkHandler.GetList)
	api.Get("/produk/:id", produkHandler.GetByID)
	api.Post("/pesanan", middleware.AuditLog(), pesananHandler.Create)
	api.Get("/donasi/ringkasan", donasiHandler.GetRingkasan)
	api.Post("/midtrans/notification", midtransHandler.HandleNotification)
	if cfg.Env == "development" {
		log.Println("PERINGATAN DEV: route /api/dev/tokens AKTIF (ENV=development)")
		api.Get("/dev/tokens", handlers.DevTokensHandler(gormDB, cfg.SupabaseJWTSecret))
	} else {
		log.Printf("Keamanan: route /api/dev/tokens NONAKTIF (ENV=%s)\n", cfg.Env)
	}

	// Route Admin/Relawan Produk dengan Middleware AuditLog + JWT + Role Check (Task 3.3, 3.4, 3.5)
	admin := api.Group("/admin")
	admin.Use(middleware.AuditLog())
	admin.Use(middleware.VerifyJWT(cfg.SupabaseJWTSecret, cfg.SupabaseProjectURL))

	// Endpoint produk dapat diakses oleh Relawan dan Admin
	produkAdmin := admin.Group("/produk")
	produkAdmin.Use(middleware.RequireRole(gormDB, models.PeranRelawan, models.PeranAdmin))
	produkAdmin.Post("", produkHandler.Create)
	produkAdmin.Post("/", produkHandler.Create)
	produkAdmin.Patch("/:id", produkHandler.Update)
	produkAdmin.Delete("/:id", produkHandler.Delete)
	produkAdmin.Patch("/:id/persetujuan", middleware.RequireRole(gormDB, models.PeranAdmin), produkHandler.ProsesPersetujuan)

	// Endpoint pesanan admin hanya dapat diakses oleh Admin (Task 4.2, 4.3)
	pesananAdmin := admin.Group("/pesanan")
	pesananAdmin.Use(middleware.RequireRole(gormDB, models.PeranAdmin))
	pesananAdmin.Get("", pesananHandler.GetList)
	pesananAdmin.Get("/", pesananHandler.GetList)
	pesananAdmin.Patch("/:id/status", pesananHandler.UpdateStatus)

	// Endpoint donasi admin hanya dapat diakses oleh Admin (Task 4.5)
	donasiAdmin := admin.Group("/donasi")
	donasiAdmin.Use(middleware.RequireRole(gormDB, models.PeranAdmin))
	donasiAdmin.Post("/penyaluran", donasiHandler.CatatPenyaluran)

	// Endpoint rekap admin hanya dapat diakses oleh Admin (Task 4.6, F-11, T-14)
	admin.Get("/rekap", middleware.RequireRole(gormDB, models.PeranAdmin), rekapHandler.GetRekap)
	admin.Get("/rekap/", middleware.RequireRole(gormDB, models.PeranAdmin), rekapHandler.GetRekap)

	log.Printf("COMITHRIFT API berjalan di port %s (%s)\n", cfg.Port, cfg.Env)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
