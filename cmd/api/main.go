// package main

// import (
// 	"context"
// 	"log"
// 	"net/http"
// 	"os"
// 	"os/signal"
// 	"syscall"
// 	"time"

// 	"github.com/go-chi/chi/v5"
// 	"github.com/joho/godotenv"

// 	"github.com/haniffaiq/go-crud-starter/internal/book"
// 	appcfg "github.com/haniffaiq/go-crud-starter/internal/config"
// 	appdb "github.com/haniffaiq/go-crud-starter/internal/db"
// 	sqlc "github.com/haniffaiq/go-crud-starter/internal/db/sqlc"
// 	httpx "github.com/haniffaiq/go-crud-starter/internal/http"
// 	"github.com/haniffaiq/go-crud-starter/internal/transaction"
// 	"github.com/haniffaiq/go-crud-starter/internal/user"
// )

// func main() {
// 	_ = godotenv.Load() // <-- LOAD .env AGAR DATABASE_URL & DB_SCHEMA KEPAKAI

// 	cfg, err := appcfg.Load()
// 	if err != nil {
// 		log.Fatalf("config: %v", err)
// 	}

// 	ctx, cancel := context.WithCancel(context.Background())
// 	defer cancel()

// 	pool, err := appdb.NewPool(ctx, cfg.DSN(), cfg.DB.MaxConns, cfg.DB.MaxIdle, cfg.DB.LifeTime)
// 	if err != nil {
// 		log.Fatalf("db: %v", err)
// 	}
// 	defer pool.Close()

// 	q := sqlc.New(pool)
// 	bookSvc := book.NewService(q)
// 	bookH := book.NewHandler(bookSvc)

// 	txSvc := transaction.NewService(q)
// 	txH := transaction.NewHandler(txSvc)

// 	// jwt config
// 	secret := []byte(os.Getenv("JWT_SECRET"))
// 	if len(secret) < 16 {
// 		log.Fatalf("JWT_SECRET too short")
// 	}
// 	exp, _ := time.ParseDuration(os.Getenv("JWT_EXPIRE"))
// 	if exp == 0 {
// 		exp = 24 * time.Hour
// 	}

// 	usrSvc := user.NewService(q, secret, exp)
// 	usrH := user.NewHandler(usrSvc)

// 	// middleware auth
// 	jwtMW := httpx.JWTAuth(secret)
// 	requireAdmin := httpx.RequireRole("admin")

// 	// router
// 	h := httpx.NewRouter(httpx.Common(),
// 		bookH,
// 		txH,
// 	)
// 	usrH.RegisterRoutes(h.(*chi.Mux), jwtMW, requireAdmin)
// 	// Jika Router lo SUDAH support ping(ctx) error, pakai ini:
// 	// ping := func(ctx context.Context) error { _, err := pool.Exec(ctx, "SELECT 1"); return err }
// 	// h := httpx.NewRouter(httpx.Common(), ping, bookH, txH)

// 	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: h}
// 	go func() {
// 		log.Printf("listening on %s", cfg.HTTPAddr)
// 		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
// 			log.Fatalf("server: %v", err)
// 		}
// 	}()

// 	stop := make(chan os.Signal, 1)
// 	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
// 	<-stop

// 	ctxShut, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
// 	defer cancel2()
// 	_ = srv.Shutdown(ctxShut)
// }

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"github.com/haniffaiq/go-crud-starter/internal/book"
	appcfg "github.com/haniffaiq/go-crud-starter/internal/config"
	appdb "github.com/haniffaiq/go-crud-starter/internal/db"
	sqlc "github.com/haniffaiq/go-crud-starter/internal/db/sqlc"
	httpx "github.com/haniffaiq/go-crud-starter/internal/http"
	"github.com/haniffaiq/go-crud-starter/internal/transaction"
	"github.com/haniffaiq/go-crud-starter/internal/user"
)

func main() {
	// Load .env (opsional: no-op kalau file gak ada)
	_ = godotenv.Load()

	// Load config (HTTP_ADDR, DATABASE_URL/DB_*, DB_SCHEMA, dll)
	cfg, err := appcfg.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Context root untuk lifecycle
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// DB pool + search_path (lihat internal/db.NewPool & cfg.DSN())
	pool, err := appdb.NewPool(ctx, cfg.DSN(), cfg.DB.MaxConns, cfg.DB.MaxIdle, cfg.DB.LifeTime)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	// SQLC queries
	q := sqlc.New(pool)

	// Services & Handlers
	bookSvc := book.NewService(q)
	bookH := book.NewHandler(bookSvc)

	txSvc := transaction.NewService(q)
	txH := transaction.NewHandler(txSvc)

	// JWT setup
	secret := []byte(os.Getenv("JWT_SECRET"))
	if len(secret) < 16 {
		log.Fatalf("JWT_SECRET too short")
	}
	exp, _ := time.ParseDuration(os.Getenv("JWT_EXPIRE"))
	if exp == 0 {
		exp = 24 * time.Hour
	}
	usrSvc := user.NewService(q, secret, exp)
	usrH := user.NewHandler(usrSvc)

	// Auth middlewares
	jwtMW := httpx.JWTAuth(secret)
	requireAdmin := httpx.RequireRole("admin")

	// Router
	r := chi.NewRouter()
	// Apply common middlewares (logger, recover, cors, dsb.)
	for _, mw := range httpx.Common() {
		r.Use(mw)
	}

	// Healthcheck (untuk docker compose)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })

	// Public / buku (ubah sesuai kebutuhan: kalau mau proteksi, bungkus dengan jwtMW)
	bookH.Register(r)

	// Transaksi: GET bebas, POST/PUT/DELETE admin only
	txH.Register(r, jwtMW, requireAdmin)

	// Auth & Users (register/login public, list/get auth, update/delete admin)
	usrH.RegisterRoutes(r, jwtMW, requireAdmin)

	// HTTP server
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: r}

	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctxShut, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel2()
	if err := srv.Shutdown(ctxShut); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
