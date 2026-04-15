package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb_auth "agrodrone/api/gen/auth"
	pb_drones "agrodrone/api/gen/drones"
	pb_fields "agrodrone/api/gen/fields"
	pb_materials "agrodrone/api/gen/materials"
	pb_orders "agrodrone/api/gen/orders"
	pb_processing "agrodrone/api/gen/processing"
	pb_reviews "agrodrone/api/gen/reviews"
	pb_users "agrodrone/api/gen/users"
	pb_workflow "agrodrone/api/gen/workflow"

	"agrodrone/internal/database"
	"agrodrone/internal/interceptor"
	"agrodrone/internal/repository"
	"agrodrone/internal/service"
	"agrodrone/internal/service/analytics"
	jwt_service "agrodrone/internal/service/jwt"

	"agrodrone/internal/transport/grpc/auth"
	"agrodrone/internal/transport/grpc/drones"
	"agrodrone/internal/transport/grpc/fields"
	"agrodrone/internal/transport/grpc/materials"
	"agrodrone/internal/transport/grpc/orders"
	processingtype "agrodrone/internal/transport/grpc/processing_type"
	"agrodrone/internal/transport/grpc/reviews"
	"agrodrone/internal/transport/grpc/users"
	"agrodrone/internal/transport/grpc/workflow"

	"agrodrone/pkg/config"
	"agrodrone/pkg/email/smtp"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/rs/cors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

type Server struct {
	grpcServer *grpc.Server
	httpServer *http.Server
	config     *config.Config
}

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.NewDatabase()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	smtpSender, err := smtp.NewSMTPSender(cfg.SMTP)
	if err != nil {
		log.Fatalf("Failed to create smtp sender: %v", err)
	}

	analyticsClient, err := analytics.NewGRPCClient(cfg.Analytics)
	if err != nil {
		log.Fatalf("Failed to connect analytics service: %v", err)
	}
	defer analyticsClient.Close()

	userRepo := repository.NewUserReposiroty(db)
	codeRepo := repository.NewCodeRepository(db)
	orderRepo := repository.NewOrdersRepository(db)
	dronesRepo := repository.NewDronesReposiroty(db)
	materialsRepo := repository.NewMaterialsRepository(db)
	fieldsRepo := repository.NewFieldsRepository(db)
	processingRepo := repository.NewProcessingTypeRepository(db)
	reviewsRepo := repository.NewReviewsRepository(db)
	workflowRepo := repository.NewWorkflowRepository(db)
	jwtManager := jwt_service.NewJWTManager(cfg.JWT)
	authInterceptor := interceptor.NewAuthInterceptor(jwtManager)

	emailService := service.NewEmailService(smtpSender, cfg.EmailConfirmation, codeRepo, userRepo)
	userService := service.NewUserService(db, userRepo, jwtManager, emailService, codeRepo)
	orderService := service.NewOrderService(orderRepo)
	objectStorageService := service.NewObjectStorageService(cfg.ObjectStorage)
	droneService := service.NewDroneService(cfg.Drone, dronesRepo, orderRepo, objectStorageService)
	materialsService := service.NewMaterialService(materialsRepo, orderRepo)
	fieldsService := service.NewFieldService(fieldsRepo)
	processingService := service.NewProcessingTypeService(processingRepo)
	reviewsService := service.NewReviewService(reviewsRepo)
	workflowService := service.NewWorkflowService(workflowRepo, orderRepo, dronesRepo, analyticsClient)

	authHandler := auth.NewAuthHandler(userService)
	userHandler := users.NewUserHandler(userService)
	orderHandler := orders.NewOrdersHandler(orderService)
	dronesHandler := drones.NewDronesHandler(droneService)
	materialsHandler := materials.NewMaterialsHandler(materialsService)
	fieldsHandler := fields.NewFieldsHandler(fieldsService)
	processingHandler := processingtype.NewProcessingTypeHandler(processingService)
	reviewsHandler := reviews.NewReviewsHandler(reviewsService)
	workflowHandler := workflow.NewWorkflowHandler(workflowService)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(authInterceptor.Unary()),
		grpc.StreamInterceptor(authInterceptor.Stream()),
		grpc.MaxRecvMsgSize(config.MaxRecvMsgSize),
		grpc.MaxSendMsgSize(config.MaxRecvMsgSize),
	)

	if authHandler != nil {
		pb_auth.RegisterAuthServiceServer(grpcServer, authHandler)
	}
	if userHandler != nil {
		pb_users.RegisterUsersServiceServer(grpcServer, userHandler)
	}
	if orderHandler != nil {
		pb_orders.RegisterOrdersServiceServer(grpcServer, orderHandler)
	}
	if dronesHandler != nil {
		pb_drones.RegisterDronesServiceServer(grpcServer, dronesHandler)
	}
	if materialsHandler != nil {
		pb_materials.RegisterMaterialsServiceServer(grpcServer, materialsHandler)
	}
	if fieldsHandler != nil {
		pb_fields.RegisterFieldsServiceServer(grpcServer, fieldsHandler)
	}
	if processingHandler != nil {
		pb_processing.RegisterProcessingServiceServer(grpcServer, processingHandler)
	}
	if reviewsHandler != nil {
		pb_reviews.RegisterReviewsServiceServer(grpcServer, reviewsHandler)
	}
	if workflowHandler != nil {
		pb_workflow.RegisterWorkflowServiceServer(grpcServer, workflowHandler)
	}
	reflection.Register(grpcServer)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mux := runtime.NewServeMux()

	m := http.NewServeMux()
	m.Handle("/", mux)

	prefix := "/docs/"

	fs := http.FileServer(http.Dir("./swagger/"))
	m.Handle(prefix, http.StripPrefix(prefix, fs))

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(config.MaxRecvMsgSize),
			grpc.MaxCallSendMsgSize(config.MaxRecvMsgSize),
		),
	}

	if err := pb_auth.RegisterAuthServiceHandlerFromEndpoint(ctx, mux, ":"+cfg.GrpcPort, opts); err != nil {
		log.Fatalf("Failed to register auth gRPC-Gateway: %v", err)
	}

	if err := pb_users.RegisterUsersServiceHandlerFromEndpoint(ctx, mux, ":"+cfg.GrpcPort, opts); err != nil {
		log.Fatalf("Failed to register user gRPC-Gateway: %v", err)
	}

	if err := pb_orders.RegisterOrdersServiceHandlerFromEndpoint(ctx, mux, ":"+cfg.GrpcPort, opts); err != nil {
		log.Fatalf("Failed to register orders gRPC-Gateway: %v", err)
	}

	if err := pb_drones.RegisterDronesServiceHandlerFromEndpoint(ctx, mux, ":"+cfg.GrpcPort, opts); err != nil {
		log.Fatalf("Failed to register drones gRPC-Gateway: %v", err)
	}

	if err := pb_materials.RegisterMaterialsServiceHandlerFromEndpoint(ctx, mux, ":"+cfg.GrpcPort, opts); err != nil {
		log.Fatalf("Failed to register materials gRPC-Gateway: %v", err)
	}

	if err := pb_fields.RegisterFieldsServiceHandlerFromEndpoint(ctx, mux, ":"+cfg.GrpcPort, opts); err != nil {
		log.Fatalf("Failed to register fields gRPC-Gateway: %v", err)
	}

	if err := pb_processing.RegisterProcessingServiceHandlerFromEndpoint(ctx, mux, ":"+cfg.GrpcPort, opts); err != nil {
		log.Fatalf("Failed to register processing gRPC-Gateway: %v", err)
	}

	if err := pb_reviews.RegisterReviewsServiceHandlerFromEndpoint(ctx, mux, ":"+cfg.GrpcPort, opts); err != nil {
		log.Fatalf("Failed to register reviews gRPC-Gateway: %v", err)
	}

	if err := pb_workflow.RegisterWorkflowServiceHandlerFromEndpoint(ctx, mux, ":"+cfg.GrpcPort, opts); err != nil {
		log.Fatalf("Failed to register workflow gRPC-Gateway: %v", err)
	}

	c := cors.New(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:3000",
			"https://droneagro.xyz",
			"https://www.droneagro.xyz",
			"https://api.droneagro.xyz",
		},
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}).Handler(m)

	server := &Server{
		grpcServer: grpcServer,
		httpServer: &http.Server{
			Addr:    ":" + cfg.HttpPort,
			Handler: c,
		},
		config: cfg,
	}

	go server.startGRPC()
	go server.startGateway()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	log.Println("Shutting down servers...")

	server.grpcServer.GracefulStop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.httpServer.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("HTTP Server shutdown failed: %v", err)
	}

	log.Println("Servers stopped.")
}

func (s *Server) startGRPC() {
	lis, err := net.Listen("tcp", ":"+s.config.GrpcPort)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("gRPC Server started on %s", s.config.GrpcPort)
	if err := s.grpcServer.Serve(lis); err != nil {
		log.Printf("gRPC Server failed: %v", err)
	}
}

func (s *Server) startGateway() {
	log.Printf("gRPC-Gateway Server started on %s", s.config.HttpPort)
	if err := s.httpServer.ListenAndServe(); err != http.ErrServerClosed {
		log.Printf("HTTP Server failed: %v", err)
	}
}
