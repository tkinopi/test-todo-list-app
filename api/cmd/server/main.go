package main

import (
	"log"
	"net"
	"net/http"
	"os"

	"example.com/training/api/internal/db"
	grpcsvc "example.com/training/api/internal/grpc"

	todov1 "example.com/training/api/gen/todo/v1"
	"google.golang.org/grpc"
)

func main() {
	httpPort := getenv("API_HTTP_PORT", "8080")
	grpcPort := getenv("API_GRPC_PORT", "50051")
	dsn := getenv("DATABASE_URL", "postgres://app:app@db:5432/app?sslmode=disable")

	pool, err := db.New(dsn)
	if err != nil {
		log.Fatalf("db connect failed: %v", err)
	}
	defer pool.Close()

	// gRPC
	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("listen grpc: %v", err)
	}
	gs := grpc.NewServer(
		grpc.UnaryInterceptor(grpcsvc.TenantUnaryInterceptor()),
	)
	todov1.RegisterTodoServiceServer(gs, grpcsvc.NewTodoServer(pool))

	// HTTP health（compose用）
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		})
		log.Printf("http health :%s", httpPort)
		if err := http.ListenAndServe(":"+httpPort, mux); err != nil {
			log.Fatalf("http health: %v", err)
		}
	}()

	log.Printf("grpc :%s", grpcPort)
	if err := gs.Serve(lis); err != nil {
		log.Fatal(err)
	}
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}
