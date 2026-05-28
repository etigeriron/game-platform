package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	adminapp "github.com/lagneid/game-platform/internal/application/admin"
	analyticsapp "github.com/lagneid/game-platform/internal/application/analytics"
	bannerapp "github.com/lagneid/game-platform/internal/application/banner"
	couponapp "github.com/lagneid/game-platform/internal/application/coupon"
	eventapp "github.com/lagneid/game-platform/internal/application/event"
	leaderboardapp "github.com/lagneid/game-platform/internal/application/leaderboard"
	mailapp "github.com/lagneid/game-platform/internal/application/mail"
	maintenanceapp "github.com/lagneid/game-platform/internal/application/maintenance"
	paymentapp "github.com/lagneid/game-platform/internal/application/payment"
	pushapp "github.com/lagneid/game-platform/internal/application/push"
	remoteconfigapp "github.com/lagneid/game-platform/internal/application/remoteconfig"
	"github.com/lagneid/game-platform/internal/delivery/grpc/interceptor"
	"github.com/lagneid/game-platform/internal/delivery/grpc/mapper"
	"github.com/lagneid/game-platform/internal/domain/entity"
	"github.com/lagneid/game-platform/internal/domain/repository"
	"github.com/lagneid/game-platform/pkg/apperror"
	adminv1 "github.com/lagneid/game-platform/gen/go/admin/v1"
	gamev1 "github.com/lagneid/game-platform/gen/go/game/v1"
)

type AdminServiceServer struct {
	adminv1.UnimplementedAdminServiceServer
	adminService        *adminapp.Service
	bannerService       *bannerapp.Service
	eventService        *eventapp.Service
	maintenanceService  *maintenanceapp.Service
	pushService         *pushapp.Service
	paymentService      *paymentapp.Service
	analyticsService    *analyticsapp.Service
	mailService         *mailapp.Service
	couponService       *couponapp.Service
	leaderboardService  *leaderboardapp.Service
	remoteConfigService *remoteconfigapp.Service
	gameRepo            repository.GameRepository
	logger              zerolog.Logger
}

func NewAdminServiceServer(
	adminService *adminapp.Service,
	bannerService *bannerapp.Service,
	eventService *eventapp.Service,
	maintenanceService *maintenanceapp.Service,
	pushService *pushapp.Service,
	paymentService *paymentapp.Service,
	analyticsService *analyticsapp.Service,
	mailService *mailapp.Service,
	couponService *couponapp.Service,
	leaderboardService *leaderboardapp.Service,
	remoteConfigService *remoteconfigapp.Service,
	gameRepo repository.GameRepository,
	logger zerolog.Logger,
) *AdminServiceServer {
	return &AdminServiceServer{
		adminService:        adminService,
		bannerService:       bannerService,
		eventService:        eventService,
		maintenanceService:  maintenanceService,
		pushService:         pushService,
		paymentService:      paymentService,
		analyticsService:    analyticsService,
		mailService:         mailService,
		couponService:       couponService,
		leaderboardService:  leaderboardService,
		remoteConfigService: remoteConfigService,
		gameRepo:            gameRepo,
		logger:              logger,
	}
}

// helper to get admin context from gRPC metadata
func getAdminID(ctx context.Context) uuid.UUID {
	id, _ := uuid.Parse(interceptor.GetAdminID(ctx))
	return id
}

func getAdminEmail(ctx context.Context) string {
	return interceptor.GetAdminEmail(ctx)
}

// requireRole checks that the admin in context has at least the given minimum role.
func requireRole(ctx context.Context, minRole string) error {
	if !interceptor.HasMinRole(ctx, minRole) {
		return mapper.ToGRPCError(apperror.ErrInsufficientPermission())
	}
	return nil
}

// validateGame checks that the given game_id exists and is not inactive.
func (s *AdminServiceServer) validateGame(ctx context.Context, gameID uuid.UUID) error {
	game, err := s.gameRepo.FindByID(ctx, gameID)
	if err != nil {
		return mapper.ToGRPCError(apperror.ErrInternal(err))
	}
	if game == nil {
		return mapper.ToGRPCError(apperror.ErrNotFound("GAME"))
	}
	return nil
}

// --- Admin Auth ---

func (s *AdminServiceServer) Login(ctx context.Context, req *adminv1.AdminLoginRequest) (*adminv1.AdminLoginResponse, error) {
	tokenPair, admin, err := s.adminService.Login(ctx, &entity.AdminLoginRequest{
		Email:    req.Email,
		Password: req.Password,
	}, "")
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminLoginResponse{
		Token: mapper.AdminAppTokenPairToProto(tokenPair.AccessToken, tokenPair.RefreshToken, tokenPair.ExpiresIn),
		Admin: mapper.AdminToProto(admin),
	}, nil
}

// --- Admin CRUD ---

func (s *AdminServiceServer) ListAdmins(ctx context.Context, req *adminv1.ListAdminsRequest) (*adminv1.ListAdminsResponse, error) {
	if err := requireRole(ctx, "super_admin"); err != nil {
		return nil, err
	}
	admins, err := s.adminService.ListAdmins(ctx)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.ListAdminsResponse{Admins: mapper.AdminsToProto(admins)}, nil
}

func (s *AdminServiceServer) CreateAdmin(ctx context.Context, req *adminv1.CreateAdminRequest) (*adminv1.Admin, error) {
	if err := requireRole(ctx, "super_admin"); err != nil {
		return nil, err
	}
	adminID := getAdminID(ctx)
	adminEmail := getAdminEmail(ctx)

	gameScopes := make([]uuid.UUID, len(req.GameScopes))
	for i, s := range req.GameScopes {
		gameScopes[i] = mapper.ToUUID(s)
	}

	created, err := s.adminService.CreateAdmin(ctx, &entity.CreateAdminRequest{
		Email:      req.Email,
		Password:   req.Password,
		Name:       req.Name,
		Role:       req.Role,
		GameScopes: gameScopes,
	}, adminID, adminEmail, "")
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.AdminToProto(created), nil
}

func (s *AdminServiceServer) GetAdmin(ctx context.Context, req *adminv1.GetAdminRequest) (*adminv1.Admin, error) {
	if err := requireRole(ctx, "super_admin"); err != nil {
		return nil, err
	}
	id := mapper.ToUUID(req.Id)
	admin, err := s.adminService.GetAdmin(ctx, id)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.AdminToProto(admin), nil
}

func (s *AdminServiceServer) UpdateAdmin(ctx context.Context, req *adminv1.UpdateAdminRequest) (*adminv1.Admin, error) {
	if err := requireRole(ctx, "super_admin"); err != nil {
		return nil, err
	}
	id := mapper.ToUUID(req.Id)
	adminID := getAdminID(ctx)
	adminEmail := getAdminEmail(ctx)

	updateReq := &entity.UpdateAdminRequest{
		Name:     req.Name,
		Role:     req.Role,
		Status:   req.Status,
		Password: req.Password,
	}
	if len(req.GameScopes) > 0 {
		gameScopes := make([]uuid.UUID, len(req.GameScopes))
		for i, s := range req.GameScopes {
			gameScopes[i] = mapper.ToUUID(s)
		}
		updateReq.GameScopes = &gameScopes
	}

	updated, err := s.adminService.UpdateAdmin(ctx, id, updateReq, adminID, adminEmail, "")
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.AdminToProto(updated), nil
}

func (s *AdminServiceServer) DeleteAdmin(ctx context.Context, req *adminv1.DeleteAdminRequest) (*adminv1.AdminDeleteResponse, error) {
	if err := requireRole(ctx, "super_admin"); err != nil {
		return nil, err
	}
	id := mapper.ToUUID(req.Id)
	adminID := getAdminID(ctx)
	adminEmail := getAdminEmail(ctx)

	if err := s.adminService.DeleteAdmin(ctx, id, adminID, adminEmail, ""); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminDeleteResponse{}, nil
}

// --- Game Management ---

func (s *AdminServiceServer) ListGames(ctx context.Context, req *adminv1.ListGamesRequest) (*adminv1.ListGamesResponse, error) {
	games, err := s.adminService.ListGames(ctx)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.ListGamesResponse{Games: mapper.GamesToAdminProto(games)}, nil
}

func (s *AdminServiceServer) GetGame(ctx context.Context, req *adminv1.GetGameRequest) (*adminv1.Game, error) {
	gameID := mapper.ToUUID(req.GameId)
	game, err := s.adminService.GetGame(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.GameToAdminProto(game), nil
}

func (s *AdminServiceServer) CreateGame(ctx context.Context, req *adminv1.CreateGameRequest) (*adminv1.Game, error) {
	if err := requireRole(ctx, "admin"); err != nil {
		return nil, err
	}
	adminID := getAdminID(ctx)
	adminEmail := getAdminEmail(ctx)

	created, err := s.adminService.CreateGame(ctx, &entity.CreateGameRequest{
		Name:        req.Name,
		PackageName: req.PackageName,
		Settings:    mapper.FromStruct(req.Settings),
	}, adminID, adminEmail, "")
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.GameToAdminProto(created), nil
}

func (s *AdminServiceServer) UpdateGame(ctx context.Context, req *adminv1.UpdateGameRequest) (*adminv1.Game, error) {
	if err := requireRole(ctx, "admin"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	adminID := getAdminID(ctx)
	adminEmail := getAdminEmail(ctx)

	updateGameReq := &entity.UpdateGameRequest{
		Name:        req.Name,
		PackageName: req.PackageName,
		Status:      req.Status,
	}
	if req.Settings != nil {
		settings := mapper.FromStruct(req.Settings)
		updateGameReq.Settings = &settings
	}

	updated, err := s.adminService.UpdateGame(ctx, gameID, updateGameReq, adminID, adminEmail, "")
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.GameToAdminProto(updated), nil
}

// --- Audit Logs ---

func (s *AdminServiceServer) ListAuditLogs(ctx context.Context, req *adminv1.ListAuditLogsRequest) (*adminv1.ListAuditLogsResponse, error) {
	if err := requireRole(ctx, "super_admin"); err != nil {
		return nil, err
	}
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 50
	}

	if req.AdminId != "" {
		adminID := mapper.ToUUID(req.AdminId)
		logs, err := s.adminService.ListAuditLogsByAdmin(ctx, adminID, limit)
		if err != nil {
			return nil, mapper.ToGRPCError(err)
		}
		return &adminv1.ListAuditLogsResponse{AuditLogs: mapper.AuditLogsToProto(logs)}, nil
	}

	logs, err := s.adminService.ListAuditLogs(ctx, limit, req.Search)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.ListAuditLogsResponse{AuditLogs: mapper.AuditLogsToProto(logs)}, nil
}

func (s *AdminServiceServer) GetAuditLog(ctx context.Context, req *adminv1.GetAuditLogRequest) (*adminv1.AuditLog, error) {
	if err := requireRole(ctx, "super_admin"); err != nil {
		return nil, err
	}
	id := mapper.ToUUID(req.Id)
	log, err := s.adminService.GetAuditLog(ctx, id)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.AuditLogToProto(log), nil
}

// --- Banner Management ---

func (s *AdminServiceServer) AdminListBanners(ctx context.Context, req *adminv1.AdminListBannersRequest) (*gamev1.ListBannersResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	banners, err := s.bannerService.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ListBannersResponse{Banners: mapper.BannersToProto(banners)}, nil
}

func (s *AdminServiceServer) AdminCreateBanner(ctx context.Context, req *adminv1.AdminCreateBannerRequest) (*gamev1.Banner, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	created, err := s.bannerService.Create(ctx, gameID, &entity.CreateBannerRequest{
		Title:     req.Title,
		ImageURL:  req.ImageUrl,
		LinkURL:   req.LinkUrl,
		LinkType:  req.LinkType,
		Position:  req.Position,
		Priority:  int(req.Priority),
		IsRolling: req.IsRolling,
		Platform:  req.Platform,
		StartAt:   req.StartAt,
		EndAt:     req.EndAt,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.BannerToProto(created), nil
}

func (s *AdminServiceServer) AdminGetBanner(ctx context.Context, req *adminv1.AdminGetBannerRequest) (*gamev1.Banner, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	bannerID := mapper.ToUUID(req.Id)
	b, err := s.bannerService.GetByID(ctx, bannerID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.BannerToProto(b), nil
}

func (s *AdminServiceServer) AdminUpdateBanner(ctx context.Context, req *adminv1.AdminUpdateBannerRequest) (*gamev1.Banner, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	bannerID := mapper.ToUUID(req.Id)
	var priority *int
	if req.Priority != nil {
		p := int(*req.Priority)
		priority = &p
	}
	updateBannerReq := &entity.UpdateBannerRequest{
		Title:     req.Title,
		ImageURL:  req.ImageUrl,
		LinkURL:   req.LinkUrl,
		LinkType:  req.LinkType,
		Position:  req.Position,
		Priority:  priority,
		IsRolling: req.IsRolling,
		Platform:  req.Platform,
		StartAt:   req.StartAt,
		EndAt:     req.EndAt,
		Status:    req.Status,
	}
	updated, err := s.bannerService.Update(ctx, bannerID, updateBannerReq)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.BannerToProto(updated), nil
}

func (s *AdminServiceServer) AdminDeleteBanner(ctx context.Context, req *adminv1.AdminDeleteBannerRequest) (*adminv1.AdminDeleteResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	bannerID := mapper.ToUUID(req.Id)
	if err := s.bannerService.Delete(ctx, bannerID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminDeleteResponse{}, nil
}

// --- Event Management ---

func (s *AdminServiceServer) AdminListEvents(ctx context.Context, req *adminv1.AdminListEventsRequest) (*gamev1.ListEventsResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	events, err := s.eventService.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ListEventsResponse{Events: mapper.EventsToProto(events)}, nil
}

func (s *AdminServiceServer) AdminCreateEvent(ctx context.Context, req *adminv1.AdminCreateEventRequest) (*gamev1.Event, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}

	createReq := &entity.CreateEventRequest{
		Title:       req.Title,
		Description: req.Description,
		EventType:   req.EventType,
		ImageURL:    req.ImageUrl,
		Rewards:     mapper.FromStruct(req.Rewards),
		Conditions:  mapper.FromStruct(req.Conditions),
		StartAt:     req.StartAt,
		EndAt:       req.EndAt,
	}
	if req.MaxParticipants != nil {
		v := int(*req.MaxParticipants)
		createReq.MaxParticipants = &v
	}

	created, err := s.eventService.Create(ctx, gameID, createReq)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.EventToProto(created), nil
}

func (s *AdminServiceServer) AdminGetEvent(ctx context.Context, req *adminv1.AdminGetEventRequest) (*gamev1.Event, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	eventID := mapper.ToUUID(req.Id)
	e, err := s.eventService.GetByID(ctx, eventID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.EventToProto(e), nil
}

func (s *AdminServiceServer) AdminUpdateEvent(ctx context.Context, req *adminv1.AdminUpdateEventRequest) (*gamev1.Event, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	eventID := mapper.ToUUID(req.Id)

	updateReq := &entity.UpdateEventRequest{
		Title:       req.Title,
		Description: req.Description,
		EventType:   req.EventType,
		ImageURL:    req.ImageUrl,
		StartAt:     req.StartAt,
		EndAt:       req.EndAt,
		Status:      req.Status,
	}
	if req.Rewards != nil {
		rewards := mapper.FromStruct(req.Rewards)
		updateReq.Rewards = &rewards
	}
	if req.Conditions != nil {
		conditions := mapper.FromStruct(req.Conditions)
		updateReq.Conditions = &conditions
	}
	if req.MaxParticipants != nil {
		v := int(*req.MaxParticipants)
		updateReq.MaxParticipants = &v
	}

	updated, err := s.eventService.Update(ctx, eventID, updateReq)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.EventToProto(updated), nil
}

func (s *AdminServiceServer) AdminDeleteEvent(ctx context.Context, req *adminv1.AdminDeleteEventRequest) (*adminv1.AdminDeleteResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	eventID := mapper.ToUUID(req.Id)
	if err := s.eventService.Delete(ctx, eventID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminDeleteResponse{}, nil
}

// --- Maintenance Management ---

func (s *AdminServiceServer) AdminListMaintenances(ctx context.Context, req *adminv1.AdminListMaintenancesRequest) (*adminv1.AdminListMaintenancesResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	list, err := s.maintenanceService.ListMaintenanceByGameID(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminListMaintenancesResponse{Maintenances: mapper.MaintenancesToProto(list)}, nil
}

func (s *AdminServiceServer) AdminCreateMaintenance(ctx context.Context, req *adminv1.AdminCreateMaintenanceRequest) (*gamev1.Maintenance, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	created, err := s.maintenanceService.CreateMaintenance(ctx, gameID, &entity.CreateMaintenanceRequest{
		Title:          req.Title,
		Message:        req.Message,
		StartAt:        req.StartAt,
		EndAt:          req.EndAt,
		IsEmergency:    req.IsEmergency,
		WhitelistIPs:   req.WhitelistIps,
		WhitelistUsers: req.WhitelistUsers,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.MaintenanceToProto(created), nil
}

func (s *AdminServiceServer) AdminGetMaintenance(ctx context.Context, req *adminv1.AdminGetMaintenanceRequest) (*gamev1.Maintenance, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	maintenanceID := mapper.ToUUID(req.Id)
	m, err := s.maintenanceService.GetMaintenanceByID(ctx, maintenanceID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.MaintenanceToProto(m), nil
}

func (s *AdminServiceServer) AdminUpdateMaintenance(ctx context.Context, req *adminv1.AdminUpdateMaintenanceRequest) (*gamev1.Maintenance, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	maintenanceID := mapper.ToUUID(req.Id)
	updateReq := &entity.UpdateMaintenanceRequest{
		StartAt:     req.StartAt,
		EndAt:       req.EndAt,
		IsEmergency: req.IsEmergency,
		Status:      req.Status,
	}
	if len(req.Title) > 0 {
		updateReq.Title = &req.Title
	}
	if len(req.Message) > 0 {
		updateReq.Message = &req.Message
	}
	if len(req.WhitelistIps) > 0 {
		updateReq.WhitelistIPs = &req.WhitelistIps
	}
	if len(req.WhitelistUsers) > 0 {
		updateReq.WhitelistUsers = &req.WhitelistUsers
	}
	updated, err := s.maintenanceService.UpdateMaintenance(ctx, maintenanceID, updateReq)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.MaintenanceToProto(updated), nil
}

// --- App Version Management ---

func (s *AdminServiceServer) AdminListAppVersions(ctx context.Context, req *adminv1.AdminListAppVersionsRequest) (*adminv1.AdminListAppVersionsResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	versions, err := s.maintenanceService.ListAppVersionsByGameID(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminListAppVersionsResponse{Versions: mapper.AppVersionsToProto(versions)}, nil
}

func (s *AdminServiceServer) AdminCreateOrUpdateAppVersion(ctx context.Context, req *adminv1.AdminCreateOrUpdateAppVersionRequest) (*gamev1.AppVersion, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	result, err := s.maintenanceService.CreateOrUpdateAppVersion(ctx, gameID, &entity.CreateAppVersionRequest{
		Platform:    req.Platform,
		Version:     req.Version,
		MinVersion:  req.MinVersion,
		StoreURL:    req.StoreUrl,
		ReleaseNote: req.ReleaseNote,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.AppVersionToProto(result), nil
}

// --- Push Management ---

func (s *AdminServiceServer) AdminSendPush(ctx context.Context, req *adminv1.AdminSendPushRequest) (*gamev1.PushSchedule, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	result, err := s.pushService.SendImmediate(ctx, gameID, &entity.SendPushRequest{
		TargetType:  req.TargetType,
		TargetValue: mapper.FromStruct(req.TargetValue),
		Title:       req.Title,
		Body:        req.Body,
		Data:        mapper.FromStruct(req.Data),
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.PushScheduleToProto(result), nil
}

func (s *AdminServiceServer) AdminListSchedules(ctx context.Context, req *adminv1.AdminListSchedulesRequest) (*adminv1.AdminListSchedulesResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	schedules, err := s.pushService.ListSchedules(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminListSchedulesResponse{Schedules: mapper.PushSchedulesToProto(schedules)}, nil
}

func (s *AdminServiceServer) AdminCreateSchedule(ctx context.Context, req *adminv1.AdminCreateScheduleRequest) (*gamev1.PushSchedule, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	created, err := s.pushService.CreateSchedule(ctx, gameID, &entity.CreatePushScheduleRequest{
		TemplateID:  req.TemplateId,
		Title:       req.Title,
		Body:        req.Body,
		TargetType:  req.TargetType,
		TargetValue: mapper.FromStruct(req.TargetValue),
		ScheduledAt: req.ScheduledAt,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.PushScheduleToProto(created), nil
}

func (s *AdminServiceServer) AdminGetSchedule(ctx context.Context, req *adminv1.AdminGetScheduleRequest) (*gamev1.PushSchedule, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	scheduleID := mapper.ToUUID(req.Id)
	schedule, err := s.pushService.GetSchedule(ctx, scheduleID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.PushScheduleToProto(schedule), nil
}

func (s *AdminServiceServer) AdminCancelSchedule(ctx context.Context, req *adminv1.AdminCancelScheduleRequest) (*adminv1.AdminDeleteResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	scheduleID := mapper.ToUUID(req.Id)
	if err := s.pushService.CancelSchedule(ctx, scheduleID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminDeleteResponse{}, nil
}

// --- Push Template Management ---

func (s *AdminServiceServer) AdminListTemplates(ctx context.Context, req *adminv1.AdminListTemplatesRequest) (*adminv1.AdminListTemplatesResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	templates, err := s.pushService.ListTemplates(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminListTemplatesResponse{Templates: mapper.PushTemplatesToProto(templates)}, nil
}

func (s *AdminServiceServer) AdminCreateTemplate(ctx context.Context, req *adminv1.AdminCreateTemplateRequest) (*gamev1.PushTemplate, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	created, err := s.pushService.CreateTemplate(ctx, gameID, &entity.CreatePushTemplateRequest{
		Name:  req.Name,
		Title: req.Title,
		Body:  req.Body,
		Data:  mapper.FromStruct(req.Data),
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.PushTemplateToProto(created), nil
}

func (s *AdminServiceServer) AdminGetTemplate(ctx context.Context, req *adminv1.AdminGetTemplateRequest) (*gamev1.PushTemplate, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	templateID := mapper.ToUUID(req.Id)
	t, err := s.pushService.GetTemplate(ctx, templateID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.PushTemplateToProto(t), nil
}

func (s *AdminServiceServer) AdminUpdateTemplate(ctx context.Context, req *adminv1.AdminUpdateTemplateRequest) (*gamev1.PushTemplate, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	templateID := mapper.ToUUID(req.Id)
	updateTemplateReq := &entity.UpdatePushTemplateRequest{
		Name:  req.Name,
		Title: req.Title,
		Body:  req.Body,
	}
	if req.Data != nil {
		data := mapper.FromStruct(req.Data)
		updateTemplateReq.Data = &data
	}
	updated, err := s.pushService.UpdateTemplate(ctx, templateID, updateTemplateReq)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.PushTemplateToProto(updated), nil
}

func (s *AdminServiceServer) AdminDeleteTemplate(ctx context.Context, req *adminv1.AdminDeleteTemplateRequest) (*adminv1.AdminDeleteResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	templateID := mapper.ToUUID(req.Id)
	if err := s.pushService.DeleteTemplate(ctx, templateID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminDeleteResponse{}, nil
}

// --- Product Management ---

func (s *AdminServiceServer) AdminListProducts(ctx context.Context, req *adminv1.AdminListProductsRequest) (*gamev1.ListProductsResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	products, err := s.paymentService.ListAllProducts(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ListProductsResponse{Products: mapper.ProductsToProto(products)}, nil
}

func (s *AdminServiceServer) AdminCreateProduct(ctx context.Context, req *adminv1.AdminCreateProductRequest) (*gamev1.Product, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	created, err := s.paymentService.CreateProduct(ctx, gameID, &entity.CreateProductRequest{
		Name:           req.Name,
		Description:    req.Description,
		ProductType:    req.ProductType,
		StoreProductID: req.StoreProductId,
		Price:          req.Price,
		Currency:       req.Currency,
		Rewards:        mapper.FromStruct(req.Rewards),
		SortOrder:      int(req.SortOrder),
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.ProductToProto(created), nil
}

func (s *AdminServiceServer) AdminUpdateProduct(ctx context.Context, req *adminv1.AdminUpdateProductRequest) (*gamev1.Product, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	productID := mapper.ToUUID(req.Id)
	updateProductReq := &entity.UpdateProductRequest{
		Name:           req.Name,
		Description:    req.Description,
		ProductType:    req.ProductType,
		StoreProductID: req.StoreProductId,
		Price:          req.Price,
		Currency:       req.Currency,
		IsActive:       req.IsActive,
	}
	if req.SortOrder != nil {
		v := int(*req.SortOrder)
		updateProductReq.SortOrder = &v
	}
	if req.Rewards != nil {
		rewards := mapper.FromStruct(req.Rewards)
		updateProductReq.Rewards = &rewards
	}

	updated, err := s.paymentService.UpdateProduct(ctx, productID, updateProductReq)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.ProductToProto(updated), nil
}

// --- Payment Management ---

func (s *AdminServiceServer) AdminListPayments(ctx context.Context, req *adminv1.AdminListPaymentsRequest) (*gamev1.ListPaymentsResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	payments, err := s.paymentService.ListPaymentsByGameID(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ListPaymentsResponse{Payments: mapper.PaymentsToProto(payments)}, nil
}

func (s *AdminServiceServer) AdminRefund(ctx context.Context, req *adminv1.AdminRefundRequest) (*gamev1.Payment, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	paymentID := mapper.ToUUID(req.Id)
	refunded, err := s.paymentService.Refund(ctx, paymentID, &entity.RefundRequest{
		Reason: req.Reason,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.PaymentToProto(refunded), nil
}

// --- Statistics ---

func (s *AdminServiceServer) AdminGetOverview(ctx context.Context, req *adminv1.AdminGetOverviewRequest) (*adminv1.StatsOverviewResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	stats, err := s.analyticsService.GetOverview(ctx, gameID, req.StartDate, req.EndDate)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.StatsOverviewToProto(stats), nil
}

func (s *AdminServiceServer) AdminGetRetention(ctx context.Context, req *adminv1.AdminGetRetentionRequest) (*adminv1.RetentionResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	data, err := s.analyticsService.GetRetention(ctx, gameID, req.StartDate, req.EndDate)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.RetentionToProto(data), nil
}

func (s *AdminServiceServer) AdminGetRevenue(ctx context.Context, req *adminv1.AdminGetRevenueRequest) (*adminv1.RevenueResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	data, err := s.analyticsService.GetRevenue(ctx, gameID, req.StartDate, req.EndDate)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.RevenueToProto(data), nil
}

func (s *AdminServiceServer) AdminGetEventStats(ctx context.Context, req *adminv1.AdminGetEventStatsRequest) (*adminv1.EventStatsResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	data, err := s.analyticsService.GetEventStats(ctx, gameID, req.StartDate, req.EndDate)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.EventStatsToProto(data), nil
}

// --- Mail Management ---

func (s *AdminServiceServer) AdminListMails(ctx context.Context, req *adminv1.AdminListMailsRequest) (*gamev1.ListMailsResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	mails, err := s.mailService.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	result := make([]*gamev1.MailMessage, len(mails))
	for i, m := range mails {
		result[i] = mapper.MailToProto(m)
	}
	return &gamev1.ListMailsResponse{Mails: result}, nil
}

func (s *AdminServiceServer) AdminSendMail(ctx context.Context, req *adminv1.AdminSendMailRequest) (*gamev1.MailMessage, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	mail, err := s.mailService.SendMail(ctx, gameID, &entity.SendMailRequest{
		SenderType:  req.SenderType,
		TargetType:  req.TargetType,
		TargetValue: mapper.FromStruct(req.TargetValue),
		Title:       req.Title,
		Body:        req.Body,
		Attachments: mapper.FromStructSlice(req.Attachments),
		ExpiresAt:   req.ExpiresAt,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.MailToProto(mail), nil
}

func (s *AdminServiceServer) AdminGetMail(ctx context.Context, req *adminv1.AdminGetMailRequest) (*gamev1.MailMessage, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	mailID := mapper.ToUUID(req.Id)
	mail, err := s.mailService.GetByID(ctx, mailID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.MailToProto(mail), nil
}

// --- Coupon Management ---

func (s *AdminServiceServer) AdminListCoupons(ctx context.Context, req *adminv1.AdminListCouponsRequest) (*adminv1.AdminListCouponsResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	coupons, err := s.couponService.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminListCouponsResponse{Coupons: mapper.CouponsToProto(coupons)}, nil
}

func (s *AdminServiceServer) AdminCreateCoupon(ctx context.Context, req *adminv1.AdminCreateCouponRequest) (*gamev1.Coupon, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	coupon, err := s.couponService.Create(ctx, gameID, &entity.CreateCouponRequest{
		Code:       req.Code,
		CouponType: req.CouponType,
		Rewards:    mapper.FromStructSlice(req.Rewards),
		MaxUses:    int(req.MaxUses),
		Conditions: mapper.FromStruct(req.Conditions),
		StartAt:    req.StartAt,
		EndAt:      req.EndAt,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.CouponToProto(coupon), nil
}

func (s *AdminServiceServer) AdminGetCoupon(ctx context.Context, req *adminv1.AdminGetCouponRequest) (*gamev1.Coupon, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	couponID := mapper.ToUUID(req.Id)
	coupon, err := s.couponService.GetByID(ctx, couponID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.CouponToProto(coupon), nil
}

func (s *AdminServiceServer) AdminUpdateCoupon(ctx context.Context, req *adminv1.AdminUpdateCouponRequest) (*gamev1.Coupon, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	couponID := mapper.ToUUID(req.Id)
	updateReq := &entity.UpdateCouponRequest{
		StartAt: req.StartAt,
		EndAt:   req.EndAt,
		Status:  req.Status,
	}
	if req.MaxUses != nil {
		v := int(*req.MaxUses)
		updateReq.MaxUses = &v
	}
	if len(req.Rewards) > 0 {
		rewards := mapper.FromStructSlice(req.Rewards)
		updateReq.Rewards = &rewards
	}
	if req.Conditions != nil {
		conditions := mapper.FromStruct(req.Conditions)
		updateReq.Conditions = &conditions
	}

	coupon, err := s.couponService.Update(ctx, couponID, updateReq)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.CouponToProto(coupon), nil
}

func (s *AdminServiceServer) AdminDeleteCoupon(ctx context.Context, req *adminv1.AdminDeleteCouponRequest) (*adminv1.AdminDeleteResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	couponID := mapper.ToUUID(req.Id)
	if err := s.couponService.Delete(ctx, couponID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminDeleteResponse{}, nil
}

// --- Leaderboard Management ---

func (s *AdminServiceServer) AdminListLeaderboards(ctx context.Context, req *adminv1.AdminListLeaderboardsRequest) (*adminv1.AdminListLeaderboardsResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	lbs, err := s.leaderboardService.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminListLeaderboardsResponse{Leaderboards: mapper.LeaderboardsToProto(lbs)}, nil
}

func (s *AdminServiceServer) AdminCreateLeaderboard(ctx context.Context, req *adminv1.AdminCreateLeaderboardRequest) (*gamev1.Leaderboard, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	lb, err := s.leaderboardService.Create(ctx, gameID, &entity.CreateLeaderboardRequest{
		Name:          req.Name,
		DisplayName:   req.DisplayName,
		SortOrder:     req.SortOrder,
		ResetSchedule: req.ResetSchedule,
		SeasonStart:   req.SeasonStart,
		SeasonEnd:     req.SeasonEnd,
		MaxEntries:    int(req.MaxEntries),
		Metadata:      mapper.FromStruct(req.Metadata),
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.LeaderboardToProto(lb), nil
}

func (s *AdminServiceServer) AdminGetLeaderboard(ctx context.Context, req *adminv1.AdminGetLeaderboardRequest) (*gamev1.Leaderboard, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	leaderboardID := mapper.ToUUID(req.Id)
	lb, err := s.leaderboardService.GetByID(ctx, leaderboardID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.LeaderboardToProto(lb), nil
}

func (s *AdminServiceServer) AdminUpdateLeaderboard(ctx context.Context, req *adminv1.AdminUpdateLeaderboardRequest) (*gamev1.Leaderboard, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	leaderboardID := mapper.ToUUID(req.Id)
	updateReq := &entity.UpdateLeaderboardRequest{
		DisplayName:   req.DisplayName,
		SortOrder:     req.SortOrder,
		ResetSchedule: req.ResetSchedule,
		SeasonStart:   req.SeasonStart,
		SeasonEnd:     req.SeasonEnd,
		Status:        req.Status,
	}
	if req.MaxEntries != nil {
		v := int(*req.MaxEntries)
		updateReq.MaxEntries = &v
	}
	if req.Metadata != nil {
		m := mapper.FromStruct(req.Metadata)
		updateReq.Metadata = &m
	}

	lb, err := s.leaderboardService.Update(ctx, leaderboardID, updateReq)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.LeaderboardToProto(lb), nil
}

func (s *AdminServiceServer) AdminDeleteLeaderboard(ctx context.Context, req *adminv1.AdminDeleteLeaderboardRequest) (*adminv1.AdminDeleteResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	leaderboardID := mapper.ToUUID(req.Id)
	if err := s.leaderboardService.Delete(ctx, gameID, leaderboardID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminDeleteResponse{}, nil
}

func (s *AdminServiceServer) AdminResetLeaderboard(ctx context.Context, req *adminv1.AdminResetLeaderboardRequest) (*adminv1.AdminDeleteResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	leaderboardID := mapper.ToUUID(req.Id)
	if err := s.leaderboardService.ResetLeaderboard(ctx, gameID, leaderboardID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminDeleteResponse{}, nil
}

// --- Remote Config Management ---

func (s *AdminServiceServer) AdminListConfigs(ctx context.Context, req *adminv1.AdminListConfigsRequest) (*adminv1.AdminListConfigsResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	configs, err := s.remoteConfigService.ListByGameID(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminListConfigsResponse{Configs: mapper.RemoteConfigsToProto(configs)}, nil
}

func (s *AdminServiceServer) AdminCreateConfig(ctx context.Context, req *adminv1.AdminCreateConfigRequest) (*gamev1.RemoteConfig, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	gameID := mapper.ToUUID(req.GameId)
	if err := s.validateGame(ctx, gameID); err != nil {
		return nil, err
	}
	cfg, err := s.remoteConfigService.Create(ctx, gameID, &entity.CreateRemoteConfigRequest{
		Key:         req.Key,
		Value:       mapper.FromValue(req.Value),
		ValueType:   req.ValueType,
		Description: req.Description,
		Conditions:  mapper.FromStruct(req.Conditions),
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.RemoteConfigToProto(cfg), nil
}

func (s *AdminServiceServer) AdminGetConfig(ctx context.Context, req *adminv1.AdminGetConfigRequest) (*gamev1.RemoteConfig, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	configID := mapper.ToUUID(req.Id)
	cfg, err := s.remoteConfigService.GetByID(ctx, configID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.RemoteConfigToProto(cfg), nil
}

func (s *AdminServiceServer) AdminUpdateConfig(ctx context.Context, req *adminv1.AdminUpdateConfigRequest) (*gamev1.RemoteConfig, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	configID := mapper.ToUUID(req.Id)
	updateReq := &entity.UpdateRemoteConfigRequest{
		Value:       mapper.FromValue(req.Value),
		ValueType:   req.ValueType,
		Description: req.Description,
		Status:      req.Status,
	}
	if req.Conditions != nil {
		conditions := mapper.FromStruct(req.Conditions)
		updateReq.Conditions = &conditions
	}

	cfg, err := s.remoteConfigService.Update(ctx, configID, updateReq)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.RemoteConfigToProto(cfg), nil
}

func (s *AdminServiceServer) AdminDeleteConfig(ctx context.Context, req *adminv1.AdminDeleteConfigRequest) (*adminv1.AdminDeleteResponse, error) {
	if err := requireRole(ctx, "operator"); err != nil {
		return nil, err
	}
	configID := mapper.ToUUID(req.Id)
	if err := s.remoteConfigService.Delete(ctx, configID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &adminv1.AdminDeleteResponse{}, nil
}
