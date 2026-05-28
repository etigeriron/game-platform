#include <iostream>
#include <memory>
#include <vector>
#include "gameplatform_client.h"
#include "auth_service.h"
#include "game_service.h"
#include "gameplatform_error.h"

static const std::string GAME_ID = "your-game-id";

int main() {
    try {
        // ============================================================
        // 1. Initialize client with options
        // ============================================================
        auto client = std::make_shared<gameplatform::GamePlatformClient>("localhost:51316", true);
        client->retry_options.max_retries = 3;
        client->retry_options.initial_backoff_ms = 200;
        client->retry_options.max_backoff_ms = 5000;
        client->retry_options.backoff_multiplier = 2.0;

        // ============================================================
        // 2. Authentication
        // ============================================================
        std::cout << "\n=== Authentication ===" << std::endl;

        auto tokens = client->auth().guest_login("device-example-12345");
        std::cout << "Logged in! Access token expires in " << tokens.expires_in << "s" << std::endl;
        std::cout << "Token expired? " << (client->is_token_expired() ? "true" : "false") << std::endl;

        try {
            client->auth().refresh_token();
            std::cout << "Token refreshed successfully" << std::endl;
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "Token refresh: " << ex.what() << std::endl;
        }

        // ============================================================
        // 3. Game Init
        // ============================================================
        std::cout << "\n=== Game Init ===" << std::endl;
        try {
            auto init_resp = client->game().game_init(GAME_ID, "ios");
            if (init_resp.has_maintenance()) {
                std::cout << "Maintenance: " << init_resp.maintenance().status() << std::endl;
            }
            if (init_resp.has_version()) {
                std::cout << "Version: " << init_resp.version().version()
                          << " (min: " << init_resp.version().min_version() << ")" << std::endl;
            }
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "GameInit error: " << ex.what() << std::endl;
        }

        // ============================================================
        // 4. Banners
        // ============================================================
        std::cout << "\n=== Banners ===" << std::endl;
        try {
            auto banners_resp = client->game().list_active_banners(GAME_ID, "ios");
            std::cout << "Found " << banners_resp.banners_size() << " active banners" << std::endl;
            for (int i = 0; i < banners_resp.banners_size(); i++) {
                const auto& b = banners_resp.banners(i);
                std::cout << "  - [" << b.position() << "] " << b.title()
                          << " -> " << b.link_url() << std::endl;
            }
            if (banners_resp.banners_size() > 0) {
                client->game().record_banner_click(GAME_ID, banners_resp.banners(0).id());
                std::cout << "  Clicked banner: " << banners_resp.banners(0).title() << std::endl;
            }
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "Banners error: " << ex.what() << std::endl;
        }

        // ============================================================
        // 5. Events
        // ============================================================
        std::cout << "\n=== Events ===" << std::endl;
        try {
            auto events_resp = client->game().list_active_events(GAME_ID);
            std::cout << "Found " << events_resp.events_size() << " active events" << std::endl;
            for (int i = 0; i < events_resp.events_size(); i++) {
                const auto& e = events_resp.events(i);
                std::cout << "  - [" << e.event_type() << "] " << e.title()
                          << " (" << e.status() << ")" << std::endl;
            }
            if (events_resp.events_size() > 0) {
                try {
                    auto p = client->game().participate_event(GAME_ID, events_resp.events(0).id());
                    std::cout << "  Participated! Rewarded: "
                              << (p.participation().rewarded() ? "true" : "false") << std::endl;
                } catch (const gameplatform::GamePlatformException& ex) {
                    std::cout << "  Participate error: " << ex.what() << std::endl;
                }
                try {
                    auto claim = client->game().claim_event_reward(GAME_ID, events_resp.events(0).id());
                    std::cout << "  Claimed! Rewarded: "
                              << (claim.participation().rewarded() ? "true" : "false") << std::endl;
                } catch (const gameplatform::GamePlatformException& ex) {
                    std::cout << "  Claim error: " << ex.what() << std::endl;
                }
            }
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "Events error: " << ex.what() << std::endl;
        }

        // ============================================================
        // 6. Push Token
        // ============================================================
        std::cout << "\n=== Push Token ===" << std::endl;
        try {
            auto push_token = client->game().register_push_token(GAME_ID, "ios", "example-fcm-token-abc123");
            std::cout << "Push token registered: " << push_token.id()
                      << " (active: " << (push_token.is_active() ? "true" : "false") << ")" << std::endl;
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "Register push error: " << ex.what() << std::endl;
        }

        try {
            client->game().unregister_push_token(GAME_ID);
            std::cout << "Push token unregistered" << std::endl;
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "Unregister push error: " << ex.what() << std::endl;
        }

        // ============================================================
        // 7. Products & Payments
        // ============================================================
        std::cout << "\n=== Products & Payments ===" << std::endl;
        try {
            auto products_resp = client->game().list_products(GAME_ID);
            std::cout << "Found " << products_resp.products_size() << " products" << std::endl;
            for (int i = 0; i < products_resp.products_size(); i++) {
                const auto& p = products_resp.products(i);
                std::cout << "  - " << p.name() << ": " << p.product_type()
                          << " " << p.price() << " " << p.currency() << std::endl;
            }
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "Products error: " << ex.what() << std::endl;
        }

        try {
            client->game().verify_receipt(GAME_ID, "apple", "product-1", "tx-123", "receipt-data");
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "VerifyReceipt (expected error with test data): " << ex.what() << std::endl;
        }

        try {
            auto payments_resp = client->game().payment_history(GAME_ID);
            std::cout << "Found " << payments_resp.payments_size() << " payments" << std::endl;
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "Payment history error: " << ex.what() << std::endl;
        }

        // ============================================================
        // 8. Analytics
        // ============================================================
        std::cout << "\n=== Analytics ===" << std::endl;
        try {
            std::vector<gameplatform::game::v1::TrackEvent> track_events;

            gameplatform::game::v1::TrackEvent event1;
            event1.set_event_name("level_complete");
            event1.set_session_id("session-abc");
            event1.set_platform("ios");
            event1.set_app_version("1.2.0");
            track_events.push_back(event1);

            gameplatform::game::v1::TrackEvent event2;
            event2.set_event_name("item_purchase");
            event2.set_platform("ios");
            event2.set_app_version("1.2.0");
            track_events.push_back(event2);

            client->game().track_events(GAME_ID, track_events);
            std::cout << "Analytics events sent successfully" << std::endl;
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "TrackEvents error: " << ex.what() << std::endl;
        }

        // ============================================================
        // 9. Mail
        // ============================================================
        std::cout << "\n=== Mail ===" << std::endl;
        try {
            auto mails_resp = client->game().list_mailbox(GAME_ID);
            std::cout << "Found " << mails_resp.mails_size() << " mails" << std::endl;
            for (int i = 0; i < mails_resp.mails_size(); i++) {
                const auto& m = mails_resp.mails(i);
                std::cout << "  - " << m.title() << ": " << m.sender_type() << std::endl;
            }
            if (mails_resp.mails_size() > 0) {
                client->game().read_mail(GAME_ID, mails_resp.mails(0).id());
                auto claimed = client->game().claim_mail(GAME_ID, mails_resp.mails(0).id());
                std::cout << "  Claimed mail: " << claimed.title() << std::endl;
            }
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "Mail error: " << ex.what() << std::endl;
        }

        // ============================================================
        // 10. Coupon
        // ============================================================
        std::cout << "\n=== Coupon ===" << std::endl;
        try {
            auto coupon_resp = client->game().redeem_coupon(GAME_ID, "WELCOME2025");
            std::cout << "Coupon redeemed! ID: " << coupon_resp.coupon_id()
                      << ", Rewards: " << coupon_resp.rewards_size() << std::endl;
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "RedeemCoupon error (expected if invalid): " << ex.what() << std::endl;
        }

        // ============================================================
        // 11. Leaderboard
        // ============================================================
        std::cout << "\n=== Leaderboard ===" << std::endl;
        std::string leaderboard_id = "weekly-score";

        try {
            auto score_resp = client->game().submit_score(GAME_ID, leaderboard_id, 9500.0);
            std::cout << "Score submitted! Rank: " << score_resp.rank() << std::endl;
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "SubmitScore error: " << ex.what() << std::endl;
        }

        try {
            auto rankings = client->game().get_rankings(GAME_ID, leaderboard_id, 10, 0);
            std::cout << "Top " << rankings.entries_size() << " rankings (total: "
                      << rankings.total() << ")" << std::endl;
            for (int i = 0; i < rankings.entries_size(); i++) {
                const auto& entry = rankings.entries(i);
                std::cout << "  #" << entry.rank() << " - User: " << entry.user_id()
                          << ", Score: " << static_cast<int64_t>(entry.score()) << std::endl;
            }
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "GetRankings error: " << ex.what() << std::endl;
        }

        try {
            auto my_rank = client->game().get_my_rank(GAME_ID, leaderboard_id);
            std::cout << "My rank: #" << my_rank.rank()
                      << " (score: " << static_cast<int64_t>(my_rank.score()) << ")" << std::endl;
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "GetMyRank error: " << ex.what() << std::endl;
        }

        // ============================================================
        // 12. Remote Config
        // ============================================================
        std::cout << "\n=== Remote Config ===" << std::endl;
        try {
            auto configs = client->game().get_client_configs(GAME_ID);
            std::cout << "Config version: " << configs.version()
                      << ", " << configs.configs_size() << " entries" << std::endl;
            for (int i = 0; i < configs.configs_size(); i++) {
                const auto& c = configs.configs(i);
                std::cout << "  " << c.key() << " = " << c.value()
                          << " (" << c.value_type() << ")" << std::endl;
            }
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "GetClientConfigs error: " << ex.what() << std::endl;
        }

        // ============================================================
        // 13. Error Handling Patterns
        // ============================================================
        std::cout << "\n=== Error Handling ===" << std::endl;
        try {
            client->game().list_active_banners("invalid-game-id");
        } catch (const gameplatform::GamePlatformException& ex) {
            std::cout << "GamePlatformException:" << std::endl;
            std::cout << "  error_code:  " << ex.error_code << std::endl;
            std::cout << "  message:     " << ex.what() << std::endl;
            std::cout << "  grpc_code:   " << ex.grpc_code << std::endl;
            std::cout << "  retryable:   " << (ex.is_retryable() ? "true" : "false") << std::endl;
            std::cout << "  auth_error:  " << (ex.is_auth_error() ? "true" : "false") << std::endl;
        }

        // ============================================================
        // 14. Logout
        // ============================================================
        std::cout << "\n=== Logout ===" << std::endl;
        client->auth().logout();
        std::cout << "Logged out successfully" << std::endl;

    } catch (const gameplatform::GamePlatformException& ex) {
        std::cerr << "Fatal error [" << ex.error_code << "]: " << ex.what()
                  << " (gRPC=" << ex.grpc_code << ")" << std::endl;
        if (ex.is_retryable()) std::cerr << "  -> This error is retryable" << std::endl;
        if (ex.is_auth_error()) std::cerr << "  -> This is an auth error" << std::endl;
        return 1;
    }

    return 0;
}
