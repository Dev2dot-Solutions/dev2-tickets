package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/nats-io/nats.go"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/config"
	"github.com/Dev2dot-Solutions/dev2-tickets/internal/database"
	"github.com/Dev2dot-Solutions/dev2-tickets/internal/email"
	"github.com/Dev2dot-Solutions/dev2-tickets/internal/handlers"
	appnats "github.com/Dev2dot-Solutions/dev2-tickets/internal/nats"
	"github.com/Dev2dot-Solutions/dev2-tickets/internal/repository"
)

func main() {
	// ---------------------------------------------------------------------------
	// Load config
	// ---------------------------------------------------------------------------
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ---------------------------------------------------------------------------
	// MongoDB
	// ---------------------------------------------------------------------------
	mongoClient, err := database.NewMongoClient(ctx, cfg.MongoURI)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoClient.Disconnect(ctx)

	mongoDB := mongoClient.Database(cfg.MongoDatabase)
	log.Printf("Connected to MongoDB: %s/%s", cfg.MongoURI, cfg.MongoDatabase)

	// ---------------------------------------------------------------------------
	// Startup migration: snake_case → lowerCamelCase document keys (idempotent)
	// ---------------------------------------------------------------------------
	repository.MigrateSnakeToCamel(ctx, mongoDB,
		[]string{"tickets", "ticket_conversations", "users"},
		map[string]string{
			"company_id":      "companyId",
			"ticket_id":       "ticketId",
			"author_id":       "authorId",
			"assigned_to":     "assignedTo",
			"created_by":      "createdBy",
			"created_at":      "createdAt",
			"updated_at":      "updatedAt",
			"workflow_status": "workflowStatus",
			"pt_item_key":     "ptItemKey",
			"synthesized_at":  "synthesizedAt",
			"asked_by":        "askedBy",
			"asked_at":        "askedAt",
			"answered_at":     "answeredAt",
		})

	// ---------------------------------------------------------------------------
	// Repositories
	// ---------------------------------------------------------------------------
	ticketRepo := repository.NewTicketMongoRepo(mongoDB)
	conversationRepo := repository.NewConversationMongoRepo(mongoDB)
	userRepo := repository.NewUserMongoRepo(mongoDB)

	// ---------------------------------------------------------------------------
	// NATS (optional — connects independently)
	// ---------------------------------------------------------------------------
	var nc *nats.Conn
	natsPublisher := appnats.NewPublisher(nil) // No-op publisher by default

	if ncConn, err := nats.Connect(cfg.NATSURL); err != nil {
		log.Printf("NATS not available at %s — continuing without NATS: %v", cfg.NATSURL, err)
	} else {
		nc = ncConn
		natsPublisher = appnats.NewPublisher(nc)
		log.Printf("Connected to NATS: %s", cfg.NATSURL)
	}
	if nc != nil {
		defer natsPublisher.Close()
		natsConsumer := appnats.NewConsumer(nc, ticketRepo, natsPublisher)
		if err := natsConsumer.Subscribe(); err != nil {
			log.Printf("Failed to subscribe %s: %v", appnats.SubjectTicketsCreate, err)
		} else {
			log.Printf("Subscribed to NATS subject: %s", appnats.SubjectTicketsCreate)
		}
	}

	// ---------------------------------------------------------------------------
	// Email sender (optional — silently skips if SMTP not configured)
	// ---------------------------------------------------------------------------
	emailSender := email.NewSender(email.Config{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		User:     cfg.SMTPUser,
		Password: cfg.SMTPPassword,
		FromName: "Dev2",
		FromAddr: cfg.ContactEmail,
	})

	// ---------------------------------------------------------------------------
	// HTTP Router
	// ---------------------------------------------------------------------------
	r := chi.NewRouter()

	// Middleware
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-User-Id"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(handlers.AuthMiddleware)
	if os.Getenv("AUTHENTIK_ISSUER") == "" {
		if os.Getenv("SERVICE_API_KEY") == "" {
			log.Printf("[auth] WARNING: AUTHENTIK_ISSUER is not set and SERVICE_API_KEY is unset — JWT-authenticated routes will return 503 and no API key fallback is configured")
		} else {
			log.Printf("[auth] WARNING: AUTHENTIK_ISSUER is not set — JWT auth is disabled; only SERVICE_API_KEY auth will work")
		}
	}

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"dev2-tickets"}`))
	})

	// Register ticket routes
	ticketHandler := handlers.NewTicketHandler(ticketRepo, conversationRepo, userRepo, natsPublisher, emailSender)
	ticketHandler.Routes(r)

	// ---------------------------------------------------------------------------
	// HTTP Server
	// ---------------------------------------------------------------------------
	addr := fmt.Sprintf(":%d", cfg.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down...")
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		srv.Shutdown(shutdownCtx)
		cancel()
	}()

	log.Printf("dev2-tickets starting on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
	log.Println("Server stopped")
}
