#pragma once
#include <string>
#include <vector>
#include <memory>
#include <grpcpp/grpcpp.h>
#include "game/v1/game.grpc.pb.h"

namespace gameplatform {

class GamePlatformClient;

class GameService {
public:
    GameService(GamePlatformClient* client, std::shared_ptr<grpc::Channel> channel);

    /// Get game initialization data.
    gameplatform::game::v1::GameInitResponse game_init(const std::string& game_id, const std::string& platform);

    /// List active banners for a game.
    gameplatform::game::v1::ListBannersResponse list_active_banners(const std::string& game_id, const std::string& platform = "");

    /// Record a banner click.
    void record_banner_click(const std::string& game_id, const std::string& banner_id);

    /// List active events.
    gameplatform::game::v1::ListEventsResponse list_active_events(const std::string& game_id);

    /// Participate in an event.
    gameplatform::game::v1::ParticipateEventResponse participate_event(const std::string& game_id, const std::string& event_id);

    /// Claim event reward.
    gameplatform::game::v1::ClaimEventRewardResponse claim_event_reward(const std::string& game_id, const std::string& event_id);

    /// Register push notification token.
    gameplatform::game::v1::PushToken register_push_token(const std::string& game_id, const std::string& platform, const std::string& token);

    /// Unregister push notification token.
    void unregister_push_token(const std::string& game_id);

    /// List available products.
    gameplatform::game::v1::ListProductsResponse list_products(const std::string& game_id);

    /// Verify a purchase receipt.
    gameplatform::game::v1::Payment verify_receipt(const std::string& game_id, const std::string& store,
                       const std::string& product_id, const std::string& transaction_id,
                       const std::string& receipt);

    /// Get payment history.
    gameplatform::game::v1::ListPaymentsResponse payment_history(const std::string& game_id);

    /// Track analytics events.
    void track_events(const std::string& game_id, const std::vector<gameplatform::game::v1::TrackEvent>& events);

    /// List mailbox messages.
    gameplatform::game::v1::ListMailsResponse list_mailbox(const std::string& game_id);

    /// Mark a mail as read.
    void read_mail(const std::string& game_id, const std::string& mail_id);

    /// Claim a mail's attachments.
    gameplatform::game::v1::MailMessage claim_mail(const std::string& game_id, const std::string& mail_id);

    /// Redeem a coupon code.
    gameplatform::game::v1::RedeemCouponResponse redeem_coupon(const std::string& game_id, const std::string& code);

    /// Submit a leaderboard score.
    gameplatform::game::v1::SubmitScoreResponse submit_score(const std::string& game_id, const std::string& leaderboard_id, double score);

    /// Get leaderboard rankings.
    gameplatform::game::v1::GetRankingsResponse get_rankings(const std::string& game_id, const std::string& leaderboard_id,
                     int limit = 100, int offset = 0);

    /// Get the current user's rank.
    gameplatform::game::v1::GetMyRankResponse get_my_rank(const std::string& game_id, const std::string& leaderboard_id);

    /// Get remote configuration.
    gameplatform::game::v1::ClientConfigResponse get_client_configs(const std::string& game_id);

private:
    GamePlatformClient* client_;
    std::shared_ptr<grpc::Channel> channel_;
    std::unique_ptr<gameplatform::game::v1::GameService::Stub> stub_;
};

} // namespace gameplatform
