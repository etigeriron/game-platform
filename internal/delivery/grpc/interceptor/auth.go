package interceptor

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	adminapp "github.com/lagneid/game-platform/internal/application/admin"
	authapp "github.com/lagneid/game-platform/internal/application/auth"
)

type contextKey string

const (
	UserIDKey  contextKey = "auth_user_id"
	TokenIDKey contextKey = "auth_token_id"

	AdminIDKey    contextKey = "admin_id"
	AdminEmailKey contextKey = "admin_email"
	AdminRoleKey  contextKey = "admin_role"
	AdminNameKey  contextKey = "admin_name"
)

// publicMethods lists RPC methods that do NOT require authentication.
var publicMethods = map[string]bool{
	"/auth.v1.AuthService/SocialLogin":  true,
	"/auth.v1.AuthService/GuestLogin":   true,
	"/auth.v1.AuthService/RefreshToken": true,
	"/admin.v1.AdminService/Login":      true,
}

// adminServicePrefix is the gRPC full method prefix for admin service RPCs.
const adminServicePrefix = "/admin.v1.AdminService/"

// isAdminMethod returns true if the given full method belongs to the admin service.
func isAdminMethod(fullMethod string) bool {
	return strings.HasPrefix(fullMethod, adminServicePrefix)
}

func AuthUnaryInterceptor(tokenService *authapp.TokenService, adminService *adminapp.Service) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		authHeader := md.Get("authorization")
		if len(authHeader) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}

		parts := strings.SplitN(authHeader[0], " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization format")
		}

		tokenStr := parts[1]

		// Admin service methods use admin token validation
		if isAdminMethod(info.FullMethod) {
			adminClaims, err := adminService.ValidateAdminToken(tokenStr)
			if err != nil {
				return nil, status.Error(codes.Unauthenticated, "invalid or expired admin token")
			}

			ctx = context.WithValue(ctx, AdminIDKey, adminClaims.AdminID)
			ctx = context.WithValue(ctx, AdminEmailKey, adminClaims.Email)
			ctx = context.WithValue(ctx, AdminRoleKey, adminClaims.Role)
			ctx = context.WithValue(ctx, AdminNameKey, adminClaims.Name)
			return handler(ctx, req)
		}

		// All other methods use user token validation
		claims, err := tokenService.ValidateToken(tokenStr)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
		}

		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, TokenIDKey, claims.TokenID)
		return handler(ctx, req)
	}
}

func GetUserID(ctx context.Context) string {
	v, _ := ctx.Value(UserIDKey).(string)
	return v
}

func GetTokenID(ctx context.Context) string {
	v, _ := ctx.Value(TokenIDKey).(string)
	return v
}

func GetAdminID(ctx context.Context) string {
	v, _ := ctx.Value(AdminIDKey).(string)
	return v
}

func GetAdminEmail(ctx context.Context) string {
	v, _ := ctx.Value(AdminEmailKey).(string)
	return v
}

func GetAdminRole(ctx context.Context) string {
	v, _ := ctx.Value(AdminRoleKey).(string)
	return v
}

func GetAdminName(ctx context.Context) string {
	v, _ := ctx.Value(AdminNameKey).(string)
	return v
}

// roleLevels maps admin role strings to their numeric level.
var roleLevels = map[string]int{
	"super_admin": 4,
	"admin":       3,
	"operator":    2,
	"viewer":      1,
}

// HasMinRole checks whether the admin role in the context meets the minimum required role.
func HasMinRole(ctx context.Context, minRole string) bool {
	role := GetAdminRole(ctx)
	return roleLevels[role] >= roleLevels[minRole]
}
