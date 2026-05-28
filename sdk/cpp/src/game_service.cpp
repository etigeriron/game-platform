#include "game_service.h"
#include "gameplatform_client.h"
#include "gameplatform_error.h"
#include "retry.h"

namespace gameplatform {

GameService::GameService(GamePlatformClient* client, std::shared_ptr<grpc::Channel> channel)
    : client_(client), channel_(std::move(channel)) {
    stub_ = gameplatform::game::v1::GameService::NewStub(channel_);
}

gameplatform::game::v1::GameInitResponse GameService::game_init(const std::string& game_id, const std::string& platform) {
    client_->log("game_init game_id=" + game_id);
    gameplatform::game::v1::GameInitRequest req;
    req.set_game_id(game_id);
    req.set_platform(platform);
    gameplatform::game::v1::GameInitResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->GameInit(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

gameplatform::game::v1::ListBannersResponse GameService::list_active_banners(const std::string& game_id, const std::string& platform) {
    client_->log("list_active_banners game_id=" + game_id);
    gameplatform::game::v1::ListActiveBannersRequest req;
    req.set_game_id(game_id);
    req.set_platform(platform);
    gameplatform::game::v1::ListBannersResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->ListActiveBanners(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

void GameService::record_banner_click(const std::string& game_id, const std::string& banner_id) {
    client_->log("record_banner_click game_id=" + game_id + " banner_id=" + banner_id);
    gameplatform::game::v1::RecordBannerClickRequest req;
    req.set_game_id(game_id);
    req.set_banner_id(banner_id);
    gameplatform::game::v1::RecordBannerClickResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->RecordBannerClick(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
}

gameplatform::game::v1::ListEventsResponse GameService::list_active_events(const std::string& game_id) {
    client_->log("list_active_events game_id=" + game_id);
    gameplatform::game::v1::ListActiveEventsRequest req;
    req.set_game_id(game_id);
    gameplatform::game::v1::ListEventsResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->ListActiveEvents(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

gameplatform::game::v1::ParticipateEventResponse GameService::participate_event(const std::string& game_id, const std::string& event_id) {
    client_->log("participate_event game_id=" + game_id + " event_id=" + event_id);
    gameplatform::game::v1::ParticipateEventRequest req;
    req.set_game_id(game_id);
    req.set_event_id(event_id);
    gameplatform::game::v1::ParticipateEventResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->ParticipateEvent(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

gameplatform::game::v1::ClaimEventRewardResponse GameService::claim_event_reward(const std::string& game_id, const std::string& event_id) {
    client_->log("claim_event_reward game_id=" + game_id + " event_id=" + event_id);
    gameplatform::game::v1::ClaimEventRewardRequest req;
    req.set_game_id(game_id);
    req.set_event_id(event_id);
    gameplatform::game::v1::ClaimEventRewardResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->ClaimEventReward(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

gameplatform::game::v1::PushToken GameService::register_push_token(const std::string& game_id, const std::string& platform, const std::string& token) {
    client_->log("register_push_token game_id=" + game_id + " platform=" + platform);
    gameplatform::game::v1::RegisterPushTokenRequest req;
    req.set_game_id(game_id);
    req.set_platform(platform);
    req.set_token(token);
    gameplatform::game::v1::PushToken resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->RegisterPushToken(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

void GameService::unregister_push_token(const std::string& game_id) {
    client_->log("unregister_push_token game_id=" + game_id);
    gameplatform::game::v1::UnregisterPushTokenRequest req;
    req.set_game_id(game_id);
    gameplatform::game::v1::UnregisterPushTokenResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->UnregisterPushToken(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
}

gameplatform::game::v1::ListProductsResponse GameService::list_products(const std::string& game_id) {
    client_->log("list_products game_id=" + game_id);
    gameplatform::game::v1::ListProductsRequest req;
    req.set_game_id(game_id);
    gameplatform::game::v1::ListProductsResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->ListProducts(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

gameplatform::game::v1::Payment GameService::verify_receipt(const std::string& game_id, const std::string& store,
                                const std::string& product_id, const std::string& transaction_id,
                                const std::string& receipt) {
    client_->log("verify_receipt game_id=" + game_id + " store=" + store);
    gameplatform::game::v1::VerifyReceiptRequest req;
    req.set_game_id(game_id);
    req.set_store(store);
    req.set_product_id(product_id);
    req.set_transaction_id(transaction_id);
    req.set_receipt(receipt);
    gameplatform::game::v1::Payment resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->VerifyReceipt(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

gameplatform::game::v1::ListPaymentsResponse GameService::payment_history(const std::string& game_id) {
    client_->log("payment_history game_id=" + game_id);
    gameplatform::game::v1::PaymentHistoryRequest req;
    req.set_game_id(game_id);
    gameplatform::game::v1::ListPaymentsResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->PaymentHistory(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

void GameService::track_events(const std::string& game_id, const std::vector<gameplatform::game::v1::TrackEvent>& events) {
    client_->log("track_events game_id=" + game_id);
    gameplatform::game::v1::TrackEventsRequest req;
    req.set_game_id(game_id);
    for (const auto& event : events) {
        *req.add_events() = event;
    }
    gameplatform::game::v1::TrackEventsResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->TrackEvents(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
}

gameplatform::game::v1::ListMailsResponse GameService::list_mailbox(const std::string& game_id) {
    client_->log("list_mailbox game_id=" + game_id);
    gameplatform::game::v1::ListMailboxRequest req;
    req.set_game_id(game_id);
    gameplatform::game::v1::ListMailsResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->ListMailbox(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

void GameService::read_mail(const std::string& game_id, const std::string& mail_id) {
    client_->log("read_mail game_id=" + game_id + " mail_id=" + mail_id);
    gameplatform::game::v1::ReadMailRequest req;
    req.set_game_id(game_id);
    req.set_mail_id(mail_id);
    gameplatform::game::v1::ReadMailResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->ReadMail(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
}

gameplatform::game::v1::MailMessage GameService::claim_mail(const std::string& game_id, const std::string& mail_id) {
    client_->log("claim_mail game_id=" + game_id + " mail_id=" + mail_id);
    gameplatform::game::v1::ClaimMailRequest req;
    req.set_game_id(game_id);
    req.set_mail_id(mail_id);
    gameplatform::game::v1::MailMessage resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->ClaimMail(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

gameplatform::game::v1::RedeemCouponResponse GameService::redeem_coupon(const std::string& game_id, const std::string& code) {
    client_->log("redeem_coupon game_id=" + game_id + " code=" + code);
    gameplatform::game::v1::RedeemCouponRequest req;
    req.set_game_id(game_id);
    req.set_code(code);
    gameplatform::game::v1::RedeemCouponResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->RedeemCoupon(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

gameplatform::game::v1::SubmitScoreResponse GameService::submit_score(const std::string& game_id, const std::string& leaderboard_id, double score) {
    client_->log("submit_score game_id=" + game_id + " leaderboard_id=" + leaderboard_id);
    gameplatform::game::v1::SubmitScoreRequest req;
    req.set_game_id(game_id);
    req.set_leaderboard_id(leaderboard_id);
    req.set_score(score);
    gameplatform::game::v1::SubmitScoreResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->SubmitScore(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

gameplatform::game::v1::GetRankingsResponse GameService::get_rankings(const std::string& game_id, const std::string& leaderboard_id,
                              int limit, int offset) {
    client_->log("get_rankings game_id=" + game_id + " leaderboard_id=" + leaderboard_id);
    gameplatform::game::v1::GetRankingsRequest req;
    req.set_game_id(game_id);
    req.set_leaderboard_id(leaderboard_id);
    req.set_limit(limit);
    req.set_offset(offset);
    gameplatform::game::v1::GetRankingsResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->GetRankings(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

gameplatform::game::v1::GetMyRankResponse GameService::get_my_rank(const std::string& game_id, const std::string& leaderboard_id) {
    client_->log("get_my_rank game_id=" + game_id + " leaderboard_id=" + leaderboard_id);
    gameplatform::game::v1::GetMyRankRequest req;
    req.set_game_id(game_id);
    req.set_leaderboard_id(leaderboard_id);
    gameplatform::game::v1::GetMyRankResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->GetMyRank(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

gameplatform::game::v1::ClientConfigResponse GameService::get_client_configs(const std::string& game_id) {
    client_->log("get_client_configs game_id=" + game_id);
    gameplatform::game::v1::GetClientConfigsRequest req;
    req.set_game_id(game_id);
    gameplatform::game::v1::ClientConfigResponse resp;
    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->GetClientConfigs(&ctx, req, &resp);
    });
    if (!status.ok()) throw GamePlatformException::from_status(status);
    return resp;
}

} // namespace gameplatform
