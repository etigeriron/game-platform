package gameplatformsdk

import (
	"context"
	"fmt"

	"google.golang.org/grpc"

	gamev1 "github.com/lagneid/game-platform/sdk/go/proto/game/v1"
)

// GameService wraps gRPC game operations.
type GameService struct {
	client   *GamePlatformClient
	grpcStub gamev1.GameServiceClient
}

func newGameService(c *GamePlatformClient, conn *grpc.ClientConn) *GameService {
	return &GameService{
		client:   c,
		grpcStub: gamev1.NewGameServiceClient(conn),
	}
}

// GameInit retrieves game initialization data.
func (s *GameService) GameInit(ctx context.Context, gameID, platform string) (*gamev1.GameInitResponse, error) {
	s.client.log(fmt.Sprintf("GameInit gameId=%s", gameID))
	return withRetry(ctx, s.client.retryOpts, func() (*gamev1.GameInitResponse, error) {
		return s.grpcStub.GameInit(ctx, &gamev1.GameInitRequest{
			GameId:   gameID,
			Platform: platform,
		})
	})
}

// ListActiveBanners returns active banners for a game.
func (s *GameService) ListActiveBanners(ctx context.Context, gameID, platform string) ([]*gamev1.Banner, error) {
	s.client.log(fmt.Sprintf("ListActiveBanners gameId=%s", gameID))
	resp, err := withRetry(ctx, s.client.retryOpts, func() (*gamev1.ListBannersResponse, error) {
		return s.grpcStub.ListActiveBanners(ctx, &gamev1.ListActiveBannersRequest{
			GameId:   gameID,
			Platform: platform,
		})
	})
	if err != nil {
		return nil, err
	}
	return resp.Banners, nil
}

// RecordBannerClick records a click on a banner.
func (s *GameService) RecordBannerClick(ctx context.Context, gameID, bannerID string) error {
	s.client.log(fmt.Sprintf("RecordBannerClick gameId=%s bannerId=%s", gameID, bannerID))
	_, err := withRetry(ctx, s.client.retryOpts, func() (*gamev1.RecordBannerClickResponse, error) {
		return s.grpcStub.RecordBannerClick(ctx, &gamev1.RecordBannerClickRequest{
			GameId:   gameID,
			BannerId: bannerID,
		})
	})
	return err
}

// ListActiveEvents returns active events for a game.
func (s *GameService) ListActiveEvents(ctx context.Context, gameID string) ([]*gamev1.Event, error) {
	s.client.log(fmt.Sprintf("ListActiveEvents gameId=%s", gameID))
	resp, err := withRetry(ctx, s.client.retryOpts, func() (*gamev1.ListEventsResponse, error) {
		return s.grpcStub.ListActiveEvents(ctx, &gamev1.ListActiveEventsRequest{
			GameId: gameID,
		})
	})
	if err != nil {
		return nil, err
	}
	return resp.Events, nil
}

// ParticipateEvent participates in an event.
func (s *GameService) ParticipateEvent(ctx context.Context, gameID, eventID string) (*gamev1.EventParticipation, error) {
	s.client.log(fmt.Sprintf("ParticipateEvent gameId=%s eventId=%s", gameID, eventID))
	resp, err := withRetry(ctx, s.client.retryOpts, func() (*gamev1.ParticipateEventResponse, error) {
		return s.grpcStub.ParticipateEvent(ctx, &gamev1.ParticipateEventRequest{
			GameId:  gameID,
			EventId: eventID,
		})
	})
	if err != nil {
		return nil, err
	}
	return resp.Participation, nil
}

// ClaimEventReward claims an event reward.
func (s *GameService) ClaimEventReward(ctx context.Context, gameID, eventID string) (*gamev1.EventParticipation, error) {
	s.client.log(fmt.Sprintf("ClaimEventReward gameId=%s eventId=%s", gameID, eventID))
	resp, err := withRetry(ctx, s.client.retryOpts, func() (*gamev1.ClaimEventRewardResponse, error) {
		return s.grpcStub.ClaimEventReward(ctx, &gamev1.ClaimEventRewardRequest{
			GameId:  gameID,
			EventId: eventID,
		})
	})
	if err != nil {
		return nil, err
	}
	return resp.Participation, nil
}

// RegisterPushToken registers a push notification token.
func (s *GameService) RegisterPushToken(ctx context.Context, gameID, platform, token string) (*gamev1.PushToken, error) {
	s.client.log(fmt.Sprintf("RegisterPushToken gameId=%s platform=%s", gameID, platform))
	return withRetry(ctx, s.client.retryOpts, func() (*gamev1.PushToken, error) {
		return s.grpcStub.RegisterPushToken(ctx, &gamev1.RegisterPushTokenRequest{
			GameId:   gameID,
			Platform: platform,
			Token:    token,
		})
	})
}

// ListProducts returns available products for a game.
func (s *GameService) ListProducts(ctx context.Context, gameID string) ([]*gamev1.Product, error) {
	s.client.log(fmt.Sprintf("ListProducts gameId=%s", gameID))
	resp, err := withRetry(ctx, s.client.retryOpts, func() (*gamev1.ListProductsResponse, error) {
		return s.grpcStub.ListProducts(ctx, &gamev1.ListProductsRequest{
			GameId: gameID,
		})
	})
	if err != nil {
		return nil, err
	}
	return resp.Products, nil
}

// VerifyReceipt verifies a purchase receipt.
func (s *GameService) VerifyReceipt(ctx context.Context, gameID, store, productID, transactionID, receipt string) (*gamev1.Payment, error) {
	s.client.log(fmt.Sprintf("VerifyReceipt gameId=%s store=%s", gameID, store))
	return withRetry(ctx, s.client.retryOpts, func() (*gamev1.Payment, error) {
		return s.grpcStub.VerifyReceipt(ctx, &gamev1.VerifyReceiptRequest{
			GameId:        gameID,
			Store:         store,
			ProductId:     productID,
			TransactionId: transactionID,
			Receipt:       receipt,
		})
	})
}

// TrackEvents sends analytics events.
func (s *GameService) TrackEvents(ctx context.Context, gameID string, events []*gamev1.TrackEvent) error {
	s.client.log(fmt.Sprintf("TrackEvents gameId=%s count=%d", gameID, len(events)))
	req := &gamev1.TrackEventsRequest{
		GameId: gameID,
		Events: events,
	}
	_, err := withRetry(ctx, s.client.retryOpts, func() (*gamev1.TrackEventsResponse, error) {
		return s.grpcStub.TrackEvents(ctx, req)
	})
	return err
}

// RedeemCoupon redeems a coupon code.
func (s *GameService) RedeemCoupon(ctx context.Context, gameID, code string) (*gamev1.RedeemCouponResponse, error) {
	s.client.log(fmt.Sprintf("RedeemCoupon gameId=%s code=%s", gameID, code))
	return withRetry(ctx, s.client.retryOpts, func() (*gamev1.RedeemCouponResponse, error) {
		return s.grpcStub.RedeemCoupon(ctx, &gamev1.RedeemCouponRequest{
			GameId: gameID,
			Code:   code,
		})
	})
}

// SubmitScore submits a leaderboard score.
func (s *GameService) SubmitScore(ctx context.Context, gameID, leaderboardID string, score float64) (*gamev1.SubmitScoreResponse, error) {
	s.client.log(fmt.Sprintf("SubmitScore gameId=%s leaderboardId=%s", gameID, leaderboardID))
	return withRetry(ctx, s.client.retryOpts, func() (*gamev1.SubmitScoreResponse, error) {
		return s.grpcStub.SubmitScore(ctx, &gamev1.SubmitScoreRequest{
			GameId:        gameID,
			LeaderboardId: leaderboardID,
			Score:         score,
		})
	})
}

// GetRankings retrieves leaderboard rankings.
func (s *GameService) GetRankings(ctx context.Context, gameID, leaderboardID string, limit, offset int32) (*gamev1.GetRankingsResponse, error) {
	s.client.log(fmt.Sprintf("GetRankings gameId=%s leaderboardId=%s", gameID, leaderboardID))
	return withRetry(ctx, s.client.retryOpts, func() (*gamev1.GetRankingsResponse, error) {
		return s.grpcStub.GetRankings(ctx, &gamev1.GetRankingsRequest{
			GameId:        gameID,
			LeaderboardId: leaderboardID,
			Limit:         limit,
			Offset:        offset,
		})
	})
}

// GetMyRank retrieves the current user's rank.
func (s *GameService) GetMyRank(ctx context.Context, gameID, leaderboardID string) (*gamev1.GetMyRankResponse, error) {
	s.client.log(fmt.Sprintf("GetMyRank gameId=%s leaderboardId=%s", gameID, leaderboardID))
	return withRetry(ctx, s.client.retryOpts, func() (*gamev1.GetMyRankResponse, error) {
		return s.grpcStub.GetMyRank(ctx, &gamev1.GetMyRankRequest{
			GameId:        gameID,
			LeaderboardId: leaderboardID,
		})
	})
}

// GetClientConfigs retrieves remote configuration for the game.
func (s *GameService) GetClientConfigs(ctx context.Context, gameID string) (*gamev1.ClientConfigResponse, error) {
	s.client.log(fmt.Sprintf("GetClientConfigs gameId=%s", gameID))
	return withRetry(ctx, s.client.retryOpts, func() (*gamev1.ClientConfigResponse, error) {
		return s.grpcStub.GetClientConfigs(ctx, &gamev1.GetClientConfigsRequest{
			GameId: gameID,
		})
	})
}

// UnregisterPushToken removes a push notification token.
func (s *GameService) UnregisterPushToken(ctx context.Context, gameID string) error {
	s.client.log(fmt.Sprintf("UnregisterPushToken gameId=%s", gameID))
	_, err := withRetry(ctx, s.client.retryOpts, func() (*gamev1.UnregisterPushTokenResponse, error) {
		return s.grpcStub.UnregisterPushToken(ctx, &gamev1.UnregisterPushTokenRequest{
			GameId: gameID,
		})
	})
	return err
}

// PaymentHistory retrieves the payment history for a game.
func (s *GameService) PaymentHistory(ctx context.Context, gameID string) ([]*gamev1.Payment, error) {
	s.client.log(fmt.Sprintf("PaymentHistory gameId=%s", gameID))
	resp, err := withRetry(ctx, s.client.retryOpts, func() (*gamev1.ListPaymentsResponse, error) {
		return s.grpcStub.PaymentHistory(ctx, &gamev1.PaymentHistoryRequest{
			GameId: gameID,
		})
	})
	if err != nil {
		return nil, err
	}
	return resp.Payments, nil
}

// ListMailbox retrieves the user's mailbox.
func (s *GameService) ListMailbox(ctx context.Context, gameID string) ([]*gamev1.MailMessage, error) {
	s.client.log(fmt.Sprintf("ListMailbox gameId=%s", gameID))
	resp, err := withRetry(ctx, s.client.retryOpts, func() (*gamev1.ListMailsResponse, error) {
		return s.grpcStub.ListMailbox(ctx, &gamev1.ListMailboxRequest{
			GameId: gameID,
		})
	})
	if err != nil {
		return nil, err
	}
	return resp.Mails, nil
}

// ReadMail marks a mail as read.
func (s *GameService) ReadMail(ctx context.Context, gameID, mailID string) error {
	s.client.log(fmt.Sprintf("ReadMail gameId=%s mailId=%s", gameID, mailID))
	_, err := withRetry(ctx, s.client.retryOpts, func() (*gamev1.ReadMailResponse, error) {
		return s.grpcStub.ReadMail(ctx, &gamev1.ReadMailRequest{
			GameId: gameID,
			MailId: mailID,
		})
	})
	return err
}

// ClaimMail claims a mail's attachments.
func (s *GameService) ClaimMail(ctx context.Context, gameID, mailID string) (*gamev1.MailMessage, error) {
	s.client.log(fmt.Sprintf("ClaimMail gameId=%s mailId=%s", gameID, mailID))
	return withRetry(ctx, s.client.retryOpts, func() (*gamev1.MailMessage, error) {
		return s.grpcStub.ClaimMail(ctx, &gamev1.ClaimMailRequest{
			GameId: gameID,
			MailId: mailID,
		})
	})
}
