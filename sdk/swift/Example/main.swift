import Foundation
import GamePlatformSDK

let gameId = "your-game-id"

@main
struct Example {
    static func main() async {
        // ============================================================
        // 1. Initialize client with options
        // ============================================================
        let client = GamePlatformClient(
            host: "localhost",
            port: 9090,
            debug: true,
            retryOptions: RetryOptions(
                maxRetries: 3,
                initialBackoffMs: 200,
                maxBackoffMs: 5000,
                backoffMultiplier: 2.0
            )
        )

        do {
            // ============================================================
            // 2. Authentication
            // ============================================================
            print("\n=== Authentication ===")

            let tokens = try await client.auth.guestLogin(deviceId: "device-example-12345")
            print("Logged in! Access token expires in \(tokens.expiresIn)s")
            print("Token expired? \(client.isTokenExpired)")

            do {
                try await client.auth.refreshToken()
                print("Token refreshed successfully")
            } catch let error as GamePlatformError {
                print("Token refresh: \(error.errorMessage)")
            }

            // ============================================================
            // 3. Game Init
            // ============================================================
            print("\n=== Game Init ===")
            do {
                let initResp = try await client.game.gameInit(gameId: gameId, platform: "ios")
                if initResp.hasMaintenance {
                    print("Maintenance: \(initResp.maintenance.status)")
                }
                if initResp.hasVersion {
                    print("Version: \(initResp.version.version) (min: \(initResp.version.minVersion))")
                }
            } catch let error as GamePlatformError {
                print("GameInit error: \(error.errorMessage)")
            }

            // ============================================================
            // 4. Banners
            // ============================================================
            print("\n=== Banners ===")
            do {
                let banners = try await client.game.listActiveBanners(gameId: gameId, platform: "ios")
                print("Found \(banners.count) active banners")
                for b in banners {
                    print("  - [\(b.position)] \(b.title) -> \(b.linkURL)")
                }
                if !banners.isEmpty {
                    try await client.game.recordBannerClick(gameId: gameId, bannerId: banners[0].id)
                    print("  Clicked banner: \(banners[0].title)")
                }
            } catch let error as GamePlatformError {
                print("Banners error: \(error.errorMessage)")
            }

            // ============================================================
            // 5. Events
            // ============================================================
            print("\n=== Events ===")
            do {
                let events = try await client.game.listActiveEvents(gameId: gameId)
                print("Found \(events.count) active events")
                for e in events {
                    print("  - [\(e.eventType)] \(e.title) (\(e.status))")
                }
                if !events.isEmpty {
                    do {
                        let p = try await client.game.participateEvent(gameId: gameId, eventId: events[0].id)
                        print("  Participated! Rewarded: \(p.rewarded)")
                    } catch let error as GamePlatformError { print("  Participate error: \(error.errorMessage)") }

                    do {
                        let claim = try await client.game.claimEventReward(gameId: gameId, eventId: events[0].id)
                        print("  Claimed! Rewarded: \(claim.rewarded)")
                    } catch let error as GamePlatformError { print("  Claim error: \(error.errorMessage)") }
                }
            } catch let error as GamePlatformError {
                print("Events error: \(error.errorMessage)")
            }

            // ============================================================
            // 6. Push Token
            // ============================================================
            print("\n=== Push Token ===")
            do {
                let pushToken = try await client.game.registerPushToken(gameId: gameId, platform: "ios", token: "example-fcm-token-abc123")
                print("Push token registered: \(pushToken.id) (active: \(pushToken.isActive))")
            } catch let error as GamePlatformError { print("Register push error: \(error.errorMessage)") }

            do {
                try await client.game.unregisterPushToken(gameId: gameId)
                print("Push token unregistered")
            } catch let error as GamePlatformError { print("Unregister push error: \(error.errorMessage)") }

            // ============================================================
            // 7. Products & Payments
            // ============================================================
            print("\n=== Products & Payments ===")
            do {
                let products = try await client.game.listProducts(gameId: gameId)
                print("Found \(products.count) products")
                for p in products {
                    print("  - \(p.name): \(p.productType) \(p.price) \(p.currency)")
                }
            } catch let error as GamePlatformError { print("Products error: \(error.errorMessage)") }

            do {
                _ = try await client.game.verifyReceipt(gameId: gameId, store: "apple", productId: "product-1", transactionId: "tx-123", receipt: "receipt-data")
            } catch let error as GamePlatformError {
                print("VerifyReceipt (expected error with test data): \(error.errorMessage)")
            }

            do {
                let payments = try await client.game.paymentHistory(gameId: gameId)
                print("Found \(payments.count) payments")
            } catch let error as GamePlatformError { print("Payment history error: \(error.errorMessage)") }

            // ============================================================
            // 8. Analytics
            // ============================================================
            print("\n=== Analytics ===")
            do {
                var event1 = Game_V1_TrackEvent()
                event1.eventName = "level_complete"
                event1.sessionID = "session-abc"
                event1.platform = "ios"
                event1.appVersion = "1.2.0"

                var event2 = Game_V1_TrackEvent()
                event2.eventName = "item_purchase"
                event2.platform = "ios"
                event2.appVersion = "1.2.0"

                try await client.game.trackEvents(gameId: gameId, events: [event1, event2])
                print("Analytics events sent successfully")
            } catch let error as GamePlatformError { print("TrackEvents error: \(error.errorMessage)") }

            // ============================================================
            // 9. Mail
            // ============================================================
            print("\n=== Mail ===")
            do {
                let mails = try await client.game.listMailbox(gameId: gameId)
                print("Found \(mails.count) mails")
                for m in mails {
                    print("  - \(m.title): \(m.senderType)")
                }
                if !mails.isEmpty {
                    try await client.game.readMail(gameId: gameId, mailId: mails[0].id)
                    let claimed = try await client.game.claimMail(gameId: gameId, mailId: mails[0].id)
                    print("  Claimed mail: \(claimed.title)")
                }
            } catch let error as GamePlatformError { print("Mail error: \(error.errorMessage)") }

            // ============================================================
            // 10. Coupon
            // ============================================================
            print("\n=== Coupon ===")
            do {
                let couponResp = try await client.game.redeemCoupon(gameId: gameId, code: "WELCOME2025")
                print("Coupon redeemed! ID: \(couponResp.couponID), Rewards: \(couponResp.rewards.count)")
            } catch let error as GamePlatformError {
                print("RedeemCoupon error (expected if invalid): \(error.errorMessage)")
            }

            // ============================================================
            // 11. Leaderboard
            // ============================================================
            print("\n=== Leaderboard ===")
            let leaderboardId = "weekly-score"

            do {
                let scoreResp = try await client.game.submitScore(gameId: gameId, leaderboardId: leaderboardId, score: 9500.0)
                print("Score submitted! Rank: \(scoreResp.rank)")
            } catch let error as GamePlatformError { print("SubmitScore error: \(error.errorMessage)") }

            do {
                let rankings = try await client.game.getRankings(gameId: gameId, leaderboardId: leaderboardId, limit: 10, offset: 0)
                print("Top \(rankings.entries.count) rankings (total: \(rankings.total))")
                for entry in rankings.entries {
                    print("  #\(entry.rank) - User: \(entry.userID), Score: \(Int(entry.score))")
                }
            } catch let error as GamePlatformError { print("GetRankings error: \(error.errorMessage)") }

            do {
                let myRank = try await client.game.getMyRank(gameId: gameId, leaderboardId: leaderboardId)
                print("My rank: #\(myRank.rank) (score: \(Int(myRank.score)))")
            } catch let error as GamePlatformError { print("GetMyRank error: \(error.errorMessage)") }

            // ============================================================
            // 12. Remote Config
            // ============================================================
            print("\n=== Remote Config ===")
            do {
                let configs = try await client.game.getClientConfigs(gameId: gameId)
                print("Config version: \(configs.version), \(configs.configs.count) entries")
                for c in configs.configs {
                    print("  \(c.key) = \(c.value) (\(c.valueType))")
                }
            } catch let error as GamePlatformError { print("GetClientConfigs error: \(error.errorMessage)") }

            // ============================================================
            // 13. Error Handling Patterns
            // ============================================================
            print("\n=== Error Handling ===")
            do {
                _ = try await client.game.listActiveBanners(gameId: "invalid-game-id")
            } catch let error as GamePlatformError {
                print("GamePlatformError:")
                print("  errorCode:    \(error.errorCode)")
                print("  errorMessage: \(error.errorMessage)")
                print("  grpcCode:     \(error.grpcCode)")
                print("  retryable:    \(error.isRetryable)")
                print("  authError:    \(error.isAuthError)")
            }

            // ============================================================
            // 14. Logout
            // ============================================================
            print("\n=== Logout ===")
            try await client.auth.logout()
            print("Logged out successfully")

        } catch let error as GamePlatformError {
            print("Fatal error [\(error.errorCode)]: \(error.errorMessage) (grpc=\(error.grpcCode))")
            if error.isRetryable { print("  -> This error is retryable") }
            if error.isAuthError { print("  -> This is an auth error") }
        } catch {
            print("Unexpected error: \(error)")
        }
    }
}
