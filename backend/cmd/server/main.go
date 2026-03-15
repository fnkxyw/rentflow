package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"

	"rentflow/backend/docs/swagger"
	"rentflow/backend/internal/auth"
	"rentflow/backend/internal/lease"
	"rentflow/backend/internal/meter"
	"rentflow/backend/internal/notification"
	"rentflow/backend/internal/payment"
	"rentflow/backend/internal/property"
	"rentflow/backend/pkg/config"
	authpb "rentflow/backend/pkg/gen/auth"
	leasepb "rentflow/backend/pkg/gen/lease"
	meterpb "rentflow/backend/pkg/gen/meter"
	notifpb "rentflow/backend/pkg/gen/notification"
	paymentpb "rentflow/backend/pkg/gen/payment"
	propertypb "rentflow/backend/pkg/gen/property"
	"rentflow/backend/pkg/middleware"
	"rentflow/backend/pkg/postgres"
	redispkg "rentflow/backend/pkg/redis"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ── Postgres ────────────────────────────────────────────────────────────────
	pool, err := postgres.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	if err := postgres.RunMigrations(pool); err != nil {
		log.Fatalf("migrations: %v", err)
	}
	log.Println("migrations applied")

	// ── Redis ───────────────────────────────────────────────────────────────────
	_, err = redispkg.New(ctx, cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	log.Println("redis connected")

	// ── Repositories ────────────────────────────────────────────────────────────
	authRepo := auth.NewRepository(pool)
	propRepo := property.NewRepository(pool)
	leaseRepo := lease.NewRepository(pool)
	payRepo := payment.NewRepository(pool)
	meterRepo := meter.NewRepository(pool)
	notifRepo := notification.NewRepository(pool)

	// ── Services ────────────────────────────────────────────────────────────────
	notifSvc := notification.NewService(notifRepo)
	authSvc := auth.NewService(authRepo, cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)
	propSvc := property.NewService(propRepo)
	leaseSvc := lease.NewService(leaseRepo, authRepo)
	paymentSvc := payment.NewService(payRepo, leaseRepo, notifSvc)
	meterSvc := meter.NewService(meterRepo)

	// ── gRPC server ─────────────────────────────────────────────────────────────
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(middleware.AuthInterceptor(cfg.JWTSecret)),
	)
	authpb.RegisterAuthServiceServer(grpcServer, auth.NewHandler(authSvc))
	propertypb.RegisterPropertyServiceServer(grpcServer, property.NewHandler(propSvc))
	leasepb.RegisterLeaseServiceServer(grpcServer, lease.NewHandler(leaseSvc))
	paymentpb.RegisterPaymentServiceServer(grpcServer, payment.NewHandler(paymentSvc))
	meterpb.RegisterMeterServiceServer(grpcServer, meter.NewHandler(meterSvc))
	notifpb.RegisterNotificationServiceServer(grpcServer, notification.NewHandler(notifSvc))
	reflection.Register(grpcServer)

	grpcAddr := ":" + cfg.GRPCPort
	grpcLis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("grpc listen: %v", err)
	}

	go func() {
		log.Printf("gRPC server listening on %s", grpcAddr)
		if err := grpcServer.Serve(grpcLis); err != nil {
			log.Printf("gRPC server error: %v", err)
		}
	}()

	// Start payment cron after gRPC is up.
	paymentSvc.StartCron(ctx)

	// ── grpc-gateway ────────────────────────────────────────────────────────────
	gwMux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	if err := authpb.RegisterAuthServiceHandlerFromEndpoint(ctx, gwMux, grpcAddr, opts); err != nil {
		log.Fatalf("register auth gateway: %v", err)
	}
	if err := propertypb.RegisterPropertyServiceHandlerFromEndpoint(ctx, gwMux, grpcAddr, opts); err != nil {
		log.Fatalf("register property gateway: %v", err)
	}
	if err := leasepb.RegisterLeaseServiceHandlerFromEndpoint(ctx, gwMux, grpcAddr, opts); err != nil {
		log.Fatalf("register lease gateway: %v", err)
	}
	if err := paymentpb.RegisterPaymentServiceHandlerFromEndpoint(ctx, gwMux, grpcAddr, opts); err != nil {
		log.Fatalf("register payment gateway: %v", err)
	}
	if err := meterpb.RegisterMeterServiceHandlerFromEndpoint(ctx, gwMux, grpcAddr, opts); err != nil {
		log.Fatalf("register meter gateway: %v", err)
	}
	if err := notifpb.RegisterNotificationServiceHandlerFromEndpoint(ctx, gwMux, grpcAddr, opts); err != nil {
		log.Fatalf("register notification gateway: %v", err)
	}

	// ── HTTP mux (gateway + swagger) ────────────────────────────────────────────
	httpMux := http.NewServeMux()
	httpMux.Handle("/swagger/ui/", swaggerUIHandler())
	httpMux.HandleFunc("/swagger/rentflow.swagger.json", serveSwaggerJSON)
	httpMux.Handle("/", corsMiddleware(gwMux))

	httpAddr := ":" + cfg.HTTPPort
	httpServer := &http.Server{
		Addr:    httpAddr,
		Handler: httpMux,
	}

	go func() {
		log.Printf("HTTP gateway listening on %s", httpAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	// ── Graceful shutdown ────────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")

	grpcServer.GracefulStop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}
	log.Println("server stopped")
}

func serveSwaggerJSON(w http.ResponseWriter, r *http.Request) {
	data, err := swagger.JSON.ReadFile("rentflow.swagger.json")
	if err != nil {
		http.Error(w, "swagger not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}

func swaggerUIHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
  <title>RentFlow API</title>
  <meta charset="utf-8"/>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"/>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({
      url: "/swagger/rentflow.swagger.json",
      dom_id: '#swagger-ui',
      presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
      layout: "BaseLayout"
    })
  </script>
</body>
</html>`)
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, html)
	})
}

func corsMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}
