package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/mux"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	grpcapi "network_hw/backend/api/grpc"
	restapi "network_hw/backend/api/rest"
	soapapi "network_hw/backend/api/soap"
	"network_hw/backend/storage"
	pb "network_hw/proto"
)

func main() {
	dsnsStr := os.Getenv("DB_DSNS")
	if dsnsStr == "" {
		log.Fatal("DB_DSNS environment variable is required")
	}
	dsns := strings.Split(dsnsStr, ",")

	store, err := storage.NewShardedStorage(dsns)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "8080"
	}

	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "50051"
	}

	// Start gRPC server
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			log.Fatalf("Failed to listen for gRPC: %v", err)
		}
		grpcServer := grpc.NewServer()
		pb.RegisterNoteServiceServer(grpcServer, grpcapi.NewNoteServer(store))
		reflection.Register(grpcServer)
		log.Printf("gRPC server listening on port %s", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	// Start HTTP server (REST + SOAP)
	r := mux.NewRouter()
	
	restHandler := restapi.NewRestHandler(store)
	restHandler.RegisterRoutes(r.PathPrefix("/api/rest").Subrouter())

	soapHandler := soapapi.NewSoapHandler(store)
	r.PathPrefix("/api/soap").Handler(soapHandler)

	// Health check endpoint
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	log.Printf("HTTP server listening on port %s", httpPort)
	if err := http.ListenAndServe(":"+httpPort, r); err != nil {
		log.Fatalf("Failed to serve HTTP: %v", err)
	}
}
