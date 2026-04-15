package interceptor

import (
	"context"
	"strings"

	pb "agrodrone/api/gen/users"
	"agrodrone/internal/service/jwt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type contextKey string

const UserClaimsKey contextKey = "user_claims"

var rolePermissions = map[string][]string{
	pb.UserRole_MATERIAL_SUPPLIER.String(): {
		"/users.UsersService/SendEmailVerificationCode",
		"/users.UsersService/VerifyEmail",
		"/users.UsersService/UpdateUser",
		"/users.UsersService/GetUser",
		"/auth.AuthService/VerifyToken",
		"/users.UsersService/Me",

		// ==== material handlers ====
		"/materials.MaterialsService/GetMaterial",
		"/materials.MaterialsService/ListMaterials",
		"/materials.MaterialsService/CreateMaterial",
		"/materials.MaterialsService/UpdateMaterial",
		"/materials.MaterialsService/DeleteMaterial",
		"/materials.MaterialsService/GetMaterialsByUserId",

		// ==== material select handlers ====
		"/materials.MaterialsSelectService/SelectMaterial",
		"/materials.MaterialsSelectService/UnselectMaterial",
		"/materials.MaterialsSelectService/ListSelectedMaterials",

		// ===== processing type handlers =====
		"/processing.ProcessingService/GetProcessingType",
		"/processing.ProcessingService/ListProcessingTypes",

		"/reviews.ReviewsService/GetReview",
		"/reviews.ReviewsService/ListReviews",
		"/reviews.ReviewsService/CreateReview",
		"/reviews.ReviewsService/UpdateReview",
		"/reviews.ReviewsService/DeleteReview",

		"/auth.AuthService/RefreshToken",
	},
	pb.UserRole_DRONE_SUPPLIER.String(): {
		"/users.UsersService/SendEmailVerificationCode",
		"/users.UsersService/VerifyEmail",
		"/users.UsersService/UpdateUser",
		"/users.UsersService/GetUser",
		"/auth.AuthService/VerifyToken",
		"/users.UsersService/Me",

		// ===== drones handlers =====
		"/drones.DronesService/GetDrone",
		"/drones.DronesService/ListDrones",
		"/drones.DronesService/CreateDrone",
		"/drones.DronesService/UpdateDrone",
		"/drones.DronesService/DeleteDrone",
		"/drones.DronesService/GetDronesByUserId",

		// ===== drones select handlers =====
		"/drones.DronesSelectService/SelectDrone",
		"/drones.DronesSelectService/UnselectDrone",
		"/drones.DronesSelectService/ListSelectedDrones",

		"/drones.DronesService/GenerateUploadURL",
		"/drones.DronesService/GenerateDownloadURL",
		"/drones.DronesService/ConfirmUpload",

		// ===== drones recommend handlers =====
		"/drones.RecommendedService/AddRecommendedDrone",
		"/drones.RecommendedService/RemoveRecommendedDrone",
		"/drones.RecommendedService/ListRecommendedDrones",

		// ===== processing type handlers =====
		"/processing.ProcessingService/GetProcessingType",
		"/processing.ProcessingService/ListProcessingTypes",

		"/materials.MaterialsService/GetMaterial",
		"/materials.MaterialsService/ListMaterials",

		"/reviews.ReviewsService/GetReview",
		"/reviews.ReviewsService/ListReviews",
		"/reviews.ReviewsService/CreateReview",
		"/reviews.ReviewsService/UpdateReview",
		"/reviews.ReviewsService/DeleteReview",

		"/auth.AuthService/RefreshToken",
	},
	pb.UserRole_OPERATOR.String(): {
		"/users.UsersService/SendEmailVerificationCode",
		"/users.UsersService/VerifyEmail",
		"/users.UsersService/UpdateUser",
		"/users.UsersService/GetUser",
		"/auth.AuthService/VerifyToken",
		"/users.UsersService/Me",

		"/fields.FieldsService/GetField",
		"/fields.FieldsService/ListFields",

		"/orders.OrdersService/GetOrder",
		"/orders.OrdersService/ListOrders",
		"/orders.OrdersService/ListContractorOrders",
		"/orders.OrdersService/ListFieldsForOrder",
		"/orders.OrdersService/GetOrdersByOperator",
		"/orders.OrdersService/UpdateOrderStatus",

		"/processing.ProcessingService/GetProcessingType",
		"/processing.ProcessingService/ListProcessingTypes",

		"/materials.MaterialsService/GetMaterial",
		"/materials.MaterialsService/ListMaterials",

		"/reviews.ReviewsService/GetReview",
		"/reviews.ReviewsService/ListReviews",
		"/reviews.ReviewsService/CreateReview",
		"/reviews.ReviewsService/UpdateReview",
		"/reviews.ReviewsService/DeleteReview",

		"/drones.DronesService/ListDrones",
		"/drones.DronesService/ListSelectedDrones",
		"/drones.DronesService/GetDronesByUserId",
		"/materials.MaterialsService/GetMaterialsByUserId",

		"/auth.AuthService/RefreshToken",

		"/workflow.WorkflowService/AnalyzeField",
		"/workflow.WorkflowService/SplitFieldWithoutIndex",
		"/workflow.WorkflowService/MergePlots",
		"/workflow.WorkflowService/CalculateDronePaths",
		"/workflow.WorkflowService/GetInputsByOrderId",
		"/workflow.WorkflowService/GetResultByInputId",
	},
	pb.UserRole_CONTRACTOR.String(): {
		"/users.UsersService/SendEmailVerificationCode",
		"/users.UsersService/VerifyEmail",
		"/users.UsersService/UpdateUser",
		"/users.UsersService/GetUser",
		"/auth.AuthService/VerifyToken",
		"/users.UsersService/Me",

		// ===== drones handlers =====
		"/drones.DronesService/GetDrone",
		"/drones.DronesService/ListDrones",

		// ===== drones select handlers =====
		"/drones.DronesSelectService/SelectDrone",
		"/drones.DronesSelectService/UnselectDrone",
		"/drones.DronesSelectService/ListSelectedDrones",

		// ==== material handlers ====
		"/materials.MaterialsService/GetMaterial",
		"/materials.MaterialsService/ListMaterials",

		// ==== material select handlers ====
		"/materials.MaterialsSelectService/SelectMaterial",
		"/materials.MaterialsSelectService/UnselectMaterial",
		"/materials.MaterialsSelectService/ListSelectedMaterials",

		// ===== orders handlers =====
		"/orders.OrdersService/GetOrder",
		"/orders.OrdersService/ListContractorOrders",
		"/orders.OrdersService/CreateOrder",
		"/orders.OrdersService/UpdateOrder",
		"/orders.OrdersService/DeleteOrder",

		// ===== order fields handlers =====
		"/orders.OrdersService/AddFieldToOrder",
		"/orders.OrdersService/RemoveFieldFromOrder",
		"/orders.OrdersService/ListFieldsForOrder",

		"/fields.FieldsService/CreateField",
		"/fields.FieldsService/GetField",
		"/fields.FieldsService/UpdateField",
		"/fields.FieldsService/DeleteField",
		"/fields.FieldsService/ListFields",
		"/fields.FieldsService/GetFieldsByOrderId",
		"/fields.FieldsService/GetFieldsByUserId",

		// ===== active orders handlers =====
		"/orders.OrdersService/ActivateOrder",
		"/orders.OrdersService/DeactivateOrder",
		"/orders.OrdersService/GetActiveOrder",

		// ===== processing type handlers =====
		"/processing.ProcessingService/GetProcessingType",
		"/processing.ProcessingService/ListProcessingTypes",

		// ===== reviews handlers ======
		"/reviews.ReviewsService/GetReview",
		"/reviews.ReviewsService/ListReviews",
		"/reviews.ReviewsService/CreateReview",
		"/reviews.ReviewsService/UpdateReview",
		"/reviews.ReviewsService/DeleteReview",

		"/auth.AuthService/RefreshToken",

		"/workflow.WorkflowService/GetInputsByOrderId",
		"/workflow.WorkflowService/GetResultByInputId",
	},
	pb.UserRole_MANAGER.String(): {
		"/users.UsersService/SendEmailVerificationCode",
		"/users.UsersService/VerifyEmail",
		"/users.UsersService/GetUser",
		"/users.UsersService/GetUserByPhoneNumber",
		"/users.UsersService/GetUserByEmail",
		"/users.UsersService/DeleteUser",
		"/users.UsersService/ListUsers",
		"/users.UsersService/ListOperators",
		"/users.UsersService/UpdateUser",
		"/auth.AuthService/VerifyToken",
		"/users.UsersService/Me",

		// ===== drones handlers =====
		"/drones.DronesService/GetDrone",
		"/drones.DronesService/ListDrones",
		"/drones.DronesService/CreateDrone",
		"/drones.DronesService/UpdateDrone",
		"/drones.DronesService/DeleteDrone",
		"/drones.DronesService/GetDronesByUserId",

		// ===== drones select handlers =====
		"/drones.DronesSelectService/SelectDrone",
		"/drones.DronesSelectService/UnselectDrone",
		"/drones.DronesSelectService/ListSelectedDrones",

		// ===== drones recommend handlers =====
		"/drones.RecommendedService/AddRecommendedDrone",
		"/drones.RecommendedService/RemoveRecommendedDrone",
		"/drones.RecommendedService/ListRecommendedDrones",

		// ==== material handlers ====
		"/materials.MaterialsService/GetMaterial",
		"/materials.MaterialsService/ListMaterials",
		"/materials.MaterialsService/CreateMaterial",
		"/materials.MaterialsService/UpdateMaterial",
		"/materials.MaterialsService/DeleteMaterial",
		"/materials.MaterialsService/GetMaterialsByUserId",

		// ==== material select handlers ====
		"/materials.MaterialsSelectService/SelectMaterial",
		"/materials.MaterialsSelectService/UnselectMaterial",
		"/materials.MaterialsSelectService/ListSelectedMaterials",

		// ===== orders handlers =====
		"/orders.OrdersService/GetOrder",
		"/orders.OrdersService/ListOrders",
		"/orders.OrdersService/ListContractorOrders",
		"/orders.OrdersService/CreateOrder",
		"/orders.OrdersService/UpdateOrder",
		"/orders.OrdersService/UpdateOrderStatus",
		"/orders.OrdersService/DeleteOrder",
		"/orders.OrdersService/TakeOrderToWork",
		"/orders.OrdersService/GetOrdersByOperator",

		// ===== order fields handlers =====
		"/orders.OrdersService/AddFieldToOrder",
		"/orders.OrdersService/RemoveFieldFromOrder",
		"/orders.OrdersService/ListFieldsForOrder",
		"/orders.OrdersService/GetRGBFieldImage",
		"/orders.OrdersService/GetMaskedFieldImage",
		"/orders.OrdersService/GetClustersFieldImage",
		"/orders.OrdersService/GetSplitRGBFieldImage",
		"/orders.OrdersService/GetSplitMaskedFieldImage",
		"/orders.OrdersService/GetCompositeFieldImage",

		"/fields.FieldsService/CreateField",
		"/fields.FieldsService/GetField",
		"/fields.FieldsService/UpdateField",
		"/fields.FieldsService/DeleteField",
		"/fields.FieldsService/ListFields",
		"/fields.FieldsService/GetFieldsByOrderId",
		"/fields.FieldsService/GetFieldsByUserId",

		// ===== active orders handlers =====
		"/orders.OrdersService/ActivateOrder",
		"/orders.OrdersService/DeactivateOrder",
		"/orders.OrdersService/GetActiveOrder",

		// ===== processing type handlers =====
		"/processing.ProcessingService/GetProcessingType",
		"/processing.ProcessingService/ListProcessingTypes",
		"/processing.ProcessingService/CreateProcessingType",
		"/processing.ProcessingService/UpdateProcessingType",
		"/processing.ProcessingService/DeleteProcessingType",

		// ===== reviews handlers ======
		"/reviews.ReviewsService/GetReview",
		"/reviews.ReviewsService/ListReviews",
		"/reviews.ReviewsService/CreateReview",
		"/reviews.ReviewsService/UpdateReview",
		"/reviews.ReviewsService/DeleteReview",

		"/drones.DronesService/GenerateUploadURL",
		"/drones.DronesService/GenerateDownloadURL",
		"/drones.DronesService/ConfirmUpload",

		"/auth.AuthService/RefreshToken",

		"/workflow.WorkflowService/GetInputsByOrderId",
		"/workflow.WorkflowService/GetResultByInputId",
	},
	pb.UserRole_NOT_AUTHORIZED.String(): {
		"/auth.AuthService/Register",
		"/auth.AuthService/ForgotPassword",
		"/auth.AuthService/ResetPassword",
		"/auth.AuthService/Login",
		"/auth.AuthService/RefreshToken",
		"/users.UsersService/SendEmailVerificationCode",
		"/users.UsersService/VerifyEmail",

		"/drones.DronesService/GetDrone",
		"/drones.DronesService/ListDrones",

		"/materials.MaterialsService/GetMaterial",
		"/materials.MaterialsService/ListMaterials",

		"/reviews.ReviewsService/GetReview",
		"/reviews.ReviewsService/ListReviews",
	},
}

type AuthInterceptor struct {
	jwtManager *jwt.JWTManager
}

func NewAuthInterceptor(jwtManager *jwt.JWTManager) *AuthInterceptor {
	return &AuthInterceptor{jwtManager}
}

func (interceptor *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		userClaims, err := interceptor.authenticate(ctx)
		if err != nil {
			return nil, err
		}

		userRole := userClaims.Role.String()
		if !isAuthorized(userRole, info.FullMethod) {
			return nil, status.Errorf(codes.PermissionDenied, "insufficient permissions for role: %s", userRole)
		}

		ctx = context.WithValue(ctx, UserClaimsKey, *userClaims)

		return handler(ctx, req)
	}
}

func (interceptor *AuthInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		stream grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		userClaims, err := interceptor.authenticate(stream.Context())
		if err != nil {
			return err
		}

		userRole := userClaims.Role.String()
		if !isAuthorized(userRole, info.FullMethod) {
			return status.Errorf(codes.PermissionDenied, "insufficient permissions for role: %s", userRole)
		}

		ctx := context.WithValue(stream.Context(), UserClaimsKey, *userClaims)

		return handler(srv, wrapStream(stream, ctx))
	}
}

func (interceptor *AuthInterceptor) authenticate(ctx context.Context) (*jwt.UserClaims, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return &jwt.UserClaims{Role: pb.UserRole_NOT_AUTHORIZED}, nil
	}

	values := md["authorization"]
	if len(values) == 0 {
		return &jwt.UserClaims{Role: pb.UserRole_NOT_AUTHORIZED}, nil
	}

	accessToken := strings.TrimPrefix(values[0], "Bearer ")
	claims, err := interceptor.jwtManager.Verify(accessToken)
	if err != nil {
		return &jwt.UserClaims{Role: pb.UserRole_NOT_AUTHORIZED},
			status.Errorf(codes.Unauthenticated, "invalid access token: %v", err)
	}

	return claims, nil
}

func isAuthorized(role, method string) bool {
	allowedMethods, exists := rolePermissions[role]
	if !exists {
		return false
	}

	for _, allowedMethod := range allowedMethods {
		if allowedMethod == method {
			return true
		}
	}
	return false
}
