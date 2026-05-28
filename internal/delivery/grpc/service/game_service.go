package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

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
	gamev1 "github.com/lagneid/game-platform/gen/go/game/v1"
)

type GameServiceServer struct {
	gamev1.UnimplementedGameServiceServer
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
	logger              zerolog.Logger
}

func NewGameServiceServer(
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
	logger zerolog.Logger,
) *GameServiceServer {
	return &GameServiceServer{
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
		logger:              logger,
	}
}

// --- Game Init ---

func (s *GameServiceServer) GameInit(ctx context.Context, req *gamev1.GameInitRequest) (*gamev1.GameInitResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	resp, err := s.maintenanceService.GameInit(ctx, gameID, req.Platform)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.GameInitResponseToProto(resp), nil
}

// --- Banners ---

func (s *GameServiceServer) ListActiveBanners(ctx context.Context, req *gamev1.ListActiveBannersRequest) (*gamev1.ListBannersResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	banners, err := s.bannerService.ListActiveBanners(ctx, gameID, req.Platform)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ListBannersResponse{Banners: mapper.BannersToProto(banners)}, nil
}

func (s *GameServiceServer) RecordBannerClick(ctx context.Context, req *gamev1.RecordBannerClickRequest) (*gamev1.RecordBannerClickResponse, error) {
	bannerID := mapper.ToUUID(req.BannerId)
	if err := s.bannerService.RecordClick(ctx, bannerID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.RecordBannerClickResponse{}, nil
}

// --- Events ---

func (s *GameServiceServer) ListActiveEvents(ctx context.Context, req *gamev1.ListActiveEventsRequest) (*gamev1.ListEventsResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	events, err := s.eventService.ListActiveEvents(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ListEventsResponse{Events: mapper.EventsToProto(events)}, nil
}

func (s *GameServiceServer) ParticipateEvent(ctx context.Context, req *gamev1.ParticipateEventRequest) (*gamev1.ParticipateEventResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	userID, _ := uuid.Parse(interceptor.GetUserID(ctx))
	eventID := mapper.ToUUID(req.EventId)

	p, err := s.eventService.Participate(ctx, eventID, userID, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ParticipateEventResponse{Participation: mapper.EventParticipationToProto(p)}, nil
}

func (s *GameServiceServer) ClaimEventReward(ctx context.Context, req *gamev1.ClaimEventRewardRequest) (*gamev1.ClaimEventRewardResponse, error) {
	userID, _ := uuid.Parse(interceptor.GetUserID(ctx))
	eventID := mapper.ToUUID(req.EventId)

	if err := s.eventService.ClaimReward(ctx, eventID, userID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ClaimEventRewardResponse{}, nil
}

// --- Push Token ---

func (s *GameServiceServer) RegisterPushToken(ctx context.Context, req *gamev1.RegisterPushTokenRequest) (*gamev1.PushToken, error) {
	gameID := mapper.ToUUID(req.GameId)
	userID, _ := uuid.Parse(interceptor.GetUserID(ctx))

	result, err := s.pushService.RegisterToken(ctx, userID, gameID, &entity.RegisterPushTokenRequest{
		Platform: req.Platform,
		Token:    req.Token,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.PushTokenToProto(result), nil
}

func (s *GameServiceServer) UnregisterPushToken(ctx context.Context, req *gamev1.UnregisterPushTokenRequest) (*gamev1.UnregisterPushTokenResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	userID, _ := uuid.Parse(interceptor.GetUserID(ctx))

	if err := s.pushService.UnregisterToken(ctx, userID, gameID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.UnregisterPushTokenResponse{}, nil
}

// --- Products and Payments ---

func (s *GameServiceServer) ListProducts(ctx context.Context, req *gamev1.ListProductsRequest) (*gamev1.ListProductsResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	products, err := s.paymentService.ListProducts(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ListProductsResponse{Products: mapper.ProductsToProto(products)}, nil
}

func (s *GameServiceServer) VerifyReceipt(ctx context.Context, req *gamev1.VerifyReceiptRequest) (*gamev1.Payment, error) {
	gameID := mapper.ToUUID(req.GameId)
	userID, _ := uuid.Parse(interceptor.GetUserID(ctx))

	payment, err := s.paymentService.VerifyReceipt(ctx, userID, gameID, &entity.VerifyReceiptRequest{
		Store:         req.Store,
		ProductID:     req.ProductId,
		TransactionID: req.TransactionId,
		Receipt:       req.Receipt,
	})
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.PaymentToProto(payment), nil
}

func (s *GameServiceServer) PaymentHistory(ctx context.Context, req *gamev1.PaymentHistoryRequest) (*gamev1.ListPaymentsResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	userID, _ := uuid.Parse(interceptor.GetUserID(ctx))

	payments, err := s.paymentService.PaymentHistory(ctx, userID, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ListPaymentsResponse{Payments: mapper.PaymentsToProto(payments)}, nil
}

// --- Analytics ---

func (s *GameServiceServer) TrackEvents(ctx context.Context, req *gamev1.TrackEventsRequest) (*gamev1.TrackEventsResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	userID, _ := uuid.Parse(interceptor.GetUserID(ctx))

	events := make([]entity.TrackEventRequest, len(req.Events))
	for i, e := range req.Events {
		events[i] = entity.TrackEventRequest{
			EventName:  e.EventName,
			Properties: mapper.FromStruct(e.Properties),
			SessionID:  e.SessionId,
			Platform:   e.Platform,
			AppVersion: e.AppVersion,
		}
	}

	if err := s.analyticsService.TrackEvents(ctx, userID, gameID, &entity.TrackEventsRequest{
		Events: events,
	}); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.TrackEventsResponse{}, nil
}

// --- Mail ---

func (s *GameServiceServer) ListMailbox(ctx context.Context, req *gamev1.ListMailboxRequest) (*gamev1.ListMailsResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	userID, _ := uuid.Parse(interceptor.GetUserID(ctx))

	mails, err := s.mailService.ListMailbox(ctx, userID, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ListMailsResponse{Mails: mapper.MailsToProto(mails)}, nil
}

func (s *GameServiceServer) ReadMail(ctx context.Context, req *gamev1.ReadMailRequest) (*gamev1.ReadMailResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	userID, _ := uuid.Parse(interceptor.GetUserID(ctx))
	mailID := mapper.ToUUID(req.MailId)

	if err := s.mailService.ReadMail(ctx, mailID, userID, gameID); err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.ReadMailResponse{}, nil
}

func (s *GameServiceServer) ClaimMail(ctx context.Context, req *gamev1.ClaimMailRequest) (*gamev1.MailMessage, error) {
	gameID := mapper.ToUUID(req.GameId)
	userID, _ := uuid.Parse(interceptor.GetUserID(ctx))
	mailID := mapper.ToUUID(req.MailId)

	mail, err := s.mailService.ClaimMail(ctx, mailID, userID, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return mapper.MailToProto(mail), nil
}

// --- Coupon ---

func (s *GameServiceServer) RedeemCoupon(ctx context.Context, req *gamev1.RedeemCouponRequest) (*gamev1.RedeemCouponResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	userID, _ := uuid.Parse(interceptor.GetUserID(ctx))

	result, err := s.couponService.Redeem(ctx, gameID, userID, req.Code)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.RedeemCouponResponse{
		CouponId: result.CouponID.String(),
		Code:     result.Code,
		Rewards:  mapper.ToStructSlice(result.Rewards),
	}, nil
}

// --- Leaderboard ---

func (s *GameServiceServer) SubmitScore(ctx context.Context, req *gamev1.SubmitScoreRequest) (*gamev1.SubmitScoreResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	leaderboardID := mapper.ToUUID(req.LeaderboardId)
	userID := interceptor.GetUserID(ctx)

	result, err := s.leaderboardService.SubmitScore(ctx, gameID, leaderboardID, userID, req.Score)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.SubmitScoreResponse{
		UserId: result.UserID,
		Score:  result.Score,
		Rank:   result.Rank,
	}, nil
}

func (s *GameServiceServer) GetRankings(ctx context.Context, req *gamev1.GetRankingsRequest) (*gamev1.GetRankingsResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	leaderboardID := mapper.ToUUID(req.LeaderboardId)

	limit := int64(50)
	offset := int64(0)
	if req.Limit > 0 {
		limit = int64(req.Limit)
	}
	if req.Offset > 0 {
		offset = int64(req.Offset)
	}

	result, err := s.leaderboardService.GetRankings(ctx, gameID, leaderboardID, offset, limit)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}

	entries := make([]*gamev1.LeaderboardEntry, len(result.Entries))
	for i, e := range result.Entries {
		entries[i] = mapper.LeaderboardEntryToProto(e)
	}

	return &gamev1.GetRankingsResponse{
		LeaderboardId: result.LeaderboardID,
		Entries:       entries,
		Total:         result.Total,
	}, nil
}

func (s *GameServiceServer) GetMyRank(ctx context.Context, req *gamev1.GetMyRankRequest) (*gamev1.GetMyRankResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	leaderboardID := mapper.ToUUID(req.LeaderboardId)
	userID := interceptor.GetUserID(ctx)

	result, err := s.leaderboardService.GetMyRank(ctx, gameID, leaderboardID, userID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}
	return &gamev1.GetMyRankResponse{
		UserId: result.UserID,
		Score:  result.Score,
		Rank:   result.Rank,
	}, nil
}

// --- Remote Config ---

func (s *GameServiceServer) GetClientConfigs(ctx context.Context, req *gamev1.GetClientConfigsRequest) (*gamev1.ClientConfigResponse, error) {
	gameID := mapper.ToUUID(req.GameId)
	result, err := s.remoteConfigService.GetClientConfigs(ctx, gameID)
	if err != nil {
		return nil, mapper.ToGRPCError(err)
	}

	configs := make([]*gamev1.RemoteConfigEntry, len(result.Configs))
	for i, c := range result.Configs {
		configs[i] = &gamev1.RemoteConfigEntry{
			Key:       c.Key,
			Value:     mapper.ToValue(c.Value),
			ValueType: c.ValueType,
		}
	}

	return &gamev1.ClientConfigResponse{
		Configs: configs,
		Version: result.Version,
	}, nil
}
