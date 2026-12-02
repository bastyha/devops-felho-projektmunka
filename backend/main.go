package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/joho/godotenv/autoload"
	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"gardener_social_media/controllers"
	"gardener_social_media/models/challenges"
	"gardener_social_media/models/diaries"
	"gardener_social_media/models/forums"
	"gardener_social_media/models/posts"
	"gardener_social_media/models/users"
)

func index(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func readyz(db *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready\n"))
	}
}

func validateEnvironment() error {
	for _, name := range []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_NAME", "DB_PASSWORD"} {
		if strings.TrimSpace(os.Getenv(name)) == "" {
			return fmt.Errorf("%s must be set", name)
		}
	}

	if len(os.Getenv("DB_PASSWORD")) < 2 {
		return fmt.Errorf("DB_PASSWORD must be at least 2 characters")
	}

	secret := os.Getenv("SECRET_KEY")
	if len(secret) < 32 || strings.HasPrefix(secret, "replace-with-") {
		return fmt.Errorf("SECRET_KEY must be a generated value of at least 32 characters")
	}
	return nil
}

func metricsHandler(db *sqlx.DB) (http.Handler, error) {
	registry := prometheus.NewRegistry()
	requests := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests handled by the application.",
		},
		[]string{"code", "method"},
	)
	duration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests handled by the application.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method"},
	)
	databaseUp := prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "database_up",
			Help: "Whether the application can reach PostgreSQL.",
		},
		func() float64 {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if db.PingContext(ctx) != nil {
				return 0
			}
			return 1
		},
	)
	if err := registry.Register(collectors.NewGoCollector()); err != nil {
		return nil, err
	}
	if err := registry.Register(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{})); err != nil {
		return nil, err
	}
	if err := registry.Register(requests); err != nil {
		return nil, err
	}
	if err := registry.Register(duration); err != nil {
		return nil, err
	}
	if err := registry.Register(databaseUp); err != nil {
		return nil, err
	}

	http.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	handler := promhttp.InstrumentHandlerCounter(
		requests,
		promhttp.InstrumentHandlerDuration(duration, http.DefaultServeMux),
	)
	return handler, nil
}

func main() {
	if err := validateEnvironment(); err != nil {
		log.Fatal(err)
	}

	databaseURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD")),
		Host:   net.JoinHostPort(os.Getenv("DB_HOST"), os.Getenv("DB_PORT")),
		Path:   "/" + os.Getenv("DB_NAME"),
	}
	query := databaseURL.Query()
	query.Set("sslmode", "disable")
	query.Set("connect_timeout", "5")
	databaseURL.RawQuery = query.Encode()
	db, err := sqlx.Connect("postgres", databaseURL.String())

	if err != nil {
		log.Fatal("could not connect to database: ", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	posts.SetDb(db)
	users.SetDb(db)
	diaries.SetDb(db)
	forums.SetDb(db)
	challenges.SetDb(db)

	controllers.RegisterAuthFunctions()
	controllers.RegisterUserFunctions()
	controllers.RegisterDiaryFunctions()
	controllers.RegisterForumFunctions()
	controllers.RegisterPostFunctions()
	controllers.RegisterChallengeFunctions()
	controllers.RegisterWs()

	http.HandleFunc("/healthz", healthz)
	http.HandleFunc("/checkhealth", healthz)
	http.HandleFunc("/readyz", readyz(db))
	http.HandleFunc("/", index)

	handler, err := metricsHandler(db)
	if err != nil {
		log.Fatal("could not initialize metrics: ", err)
	}

	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("gardener backend listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
