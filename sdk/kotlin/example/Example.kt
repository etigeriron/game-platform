import com.gameplatform.sdk.GamePlatformClient
import com.gameplatform.sdk.GamePlatformException
import com.gameplatform.sdk.RetryOptions
import game.v1.Game.TrackEvent
import game.v1.trackEvent
import kotlinx.coroutines.runBlocking

const val GAME_ID = "your-game-id"

fun main() = runBlocking {
    // ============================================================
    // 1. Initialize client with options
    // ============================================================
    val client = GamePlatformClient(
        serverHost = "localhost",
        serverPort = 9090,
        debug = true,
        retryOptions = RetryOptions(
            maxRetries = 3,
            initialBackoffMs = 200,
            maxBackoffMs = 5000,
            backoffMultiplier = 2.0
        )
    )

    client.use { c ->
        try {
            // ============================================================
            // 2. Authentication
            // ============================================================
            println("\n=== Authentication ===")

            val tokens = c.auth.guestLogin("device-example-12345")
            println("Logged in! Access token expires in ${tokens.expiresIn}s")
            println("Token expired? ${c.isTokenExpired}")

            try {
                c.auth.refreshToken()
                println("Token refreshed successfully")
            } catch (ex: GamePlatformException) {
                println("Token refresh: ${ex.message}")
            }

            // ============================================================
            // 3. Game Init
            // ============================================================
            println("\n=== Game Init ===")
            try {
                val initResp = c.game.gameInit(GAME_ID, "ios")
                if (initResp.hasMaintenance()) {
                    println("Maintenance: ${initResp.maintenance.status}")
                }
                if (initResp.hasVersion()) {
                    println("Version: ${initResp.version.version} (min: ${initResp.version.minVersion})")
                }
            } catch (ex: GamePlatformException) {
                println("GameInit error: ${ex.message}")
            }

            // ============================================================
            // 4. Banners
            // ============================================================
            println("\n=== Banners ===")
            try {
                val banners = c.game.listActiveBanners(GAME_ID, "ios")
                println("Found ${banners.size} active banners")
                banners.forEach { b ->
                    println("  - [${b.position}] ${b.title} -> ${b.linkUrl}")
                }
                if (banners.isNotEmpty()) {
                    c.game.recordBannerClick(GAME_ID, banners[0].id)
                    println("  Clicked banner: ${banners[0].title}")
                }
            } catch (ex: GamePlatformException) {
                println("Banners error: ${ex.message}")
            }

            // ============================================================
            // 5. Events
            // ============================================================
            println("\n=== Events ===")
            try {
                val events = c.game.listActiveEvents(GAME_ID)
                println("Found ${events.size} active events")
                events.forEach { e ->
                    println("  - [${e.eventType}] ${e.title} (${e.status})")
                }
                if (events.isNotEmpty()) {
                    try {
                        val p = c.game.participateEvent(GAME_ID, events[0].id)
                        println("  Participated! Rewarded: ${p.rewarded}")
                    } catch (ex: GamePlatformException) { println("  Participate error: ${ex.message}") }

                    try {
                        val claim = c.game.claimEventReward(GAME_ID, events[0].id)
                        println("  Claimed! Rewarded: ${claim.rewarded}")
                    } catch (ex: GamePlatformException) { println("  Claim error: ${ex.message}") }
                }
            } catch (ex: GamePlatformException) {
                println("Events error: ${ex.message}")
            }

            // ============================================================
            // 6. Push Token
            // ============================================================
            println("\n=== Push Token ===")
            try {
                val pushToken = c.game.registerPushToken(GAME_ID, "ios", "example-fcm-token-abc123")
                println("Push token registered: ${pushToken.id} (active: ${pushToken.isActive})")
            } catch (ex: GamePlatformException) { println("Register push error: ${ex.message}") }

            try {
                c.game.unregisterPushToken(GAME_ID)
                println("Push token unregistered")
            } catch (ex: GamePlatformException) { println("Unregister push error: ${ex.message}") }

            // ============================================================
            // 7. Products & Payments
            // ============================================================
            println("\n=== Products & Payments ===")
            try {
                val products = c.game.listProducts(GAME_ID)
                println("Found ${products.size} products")
                products.forEach { p ->
                    println("  - ${p.name}: ${p.productType} ${p.price} ${p.currency}")
                }
            } catch (ex: GamePlatformException) { println("Products error: ${ex.message}") }

            try {
                c.game.verifyReceipt(GAME_ID, "apple", "product-1", "tx-123", "receipt-data")
            } catch (ex: GamePlatformException) {
                println("VerifyReceipt (expected error with test data): ${ex.message}")
            }

            try {
                val payments = c.game.paymentHistory(GAME_ID)
                println("Found ${payments.size} payments")
            } catch (ex: GamePlatformException) { println("Payment history error: ${ex.message}") }

            // ============================================================
            // 8. Analytics
            // ============================================================
            println("\n=== Analytics ===")
            try {
                val trackEvents = listOf(
                    trackEvent {
                        eventName = "level_complete"
                        sessionId = "session-abc"
                        platform = "ios"
                        appVersion = "1.2.0"
                    },
                    trackEvent {
                        eventName = "item_purchase"
                        platform = "ios"
                        appVersion = "1.2.0"
                    }
                )
                c.game.trackEvents(GAME_ID, trackEvents)
                println("Analytics events sent successfully")
            } catch (ex: GamePlatformException) { println("TrackEvents error: ${ex.message}") }

            // ============================================================
            // 9. Mail
            // ============================================================
            println("\n=== Mail ===")
            try {
                val mails = c.game.listMailbox(GAME_ID)
                println("Found ${mails.size} mails")
                mails.forEach { m ->
                    println("  - ${m.title}: ${m.senderType}")
                }
                if (mails.isNotEmpty()) {
                    c.game.readMail(GAME_ID, mails[0].id)
                    val claimed = c.game.claimMail(GAME_ID, mails[0].id)
                    println("  Claimed mail: ${claimed.title}")
                }
            } catch (ex: GamePlatformException) { println("Mail error: ${ex.message}") }

            // ============================================================
            // 10. Coupon
            // ============================================================
            println("\n=== Coupon ===")
            try {
                val couponResp = c.game.redeemCoupon(GAME_ID, "WELCOME2025")
                println("Coupon redeemed! ID: ${couponResp.couponId}, Rewards: ${couponResp.rewardsList.size}")
            } catch (ex: GamePlatformException) {
                println("RedeemCoupon error (expected if invalid): ${ex.message}")
            }

            // ============================================================
            // 11. Leaderboard
            // ============================================================
            println("\n=== Leaderboard ===")
            val leaderboardId = "weekly-score"

            try {
                val scoreResp = c.game.submitScore(GAME_ID, leaderboardId, 9500.0)
                println("Score submitted! Rank: ${scoreResp.rank}")
            } catch (ex: GamePlatformException) { println("SubmitScore error: ${ex.message}") }

            try {
                val rankings = c.game.getRankings(GAME_ID, leaderboardId, 10, 0)
                println("Top ${rankings.entriesList.size} rankings (total: ${rankings.total})")
                rankings.entriesList.forEach { entry ->
                    println("  #${entry.rank} - User: ${entry.userId}, Score: ${entry.score.toLong()}")
                }
            } catch (ex: GamePlatformException) { println("GetRankings error: ${ex.message}") }

            try {
                val myRank = c.game.getMyRank(GAME_ID, leaderboardId)
                println("My rank: #${myRank.rank} (score: ${myRank.score.toLong()})")
            } catch (ex: GamePlatformException) { println("GetMyRank error: ${ex.message}") }

            // ============================================================
            // 12. Remote Config
            // ============================================================
            println("\n=== Remote Config ===")
            try {
                val configs = c.game.getClientConfigs(GAME_ID)
                println("Config version: ${configs.version}, ${configs.configsList.size} entries")
                configs.configsList.forEach { cfg ->
                    println("  ${cfg.key} = ${cfg.value} (${cfg.valueType})")
                }
            } catch (ex: GamePlatformException) { println("GetClientConfigs error: ${ex.message}") }

            // ============================================================
            // 13. Error Handling Patterns
            // ============================================================
            println("\n=== Error Handling ===")
            try {
                c.game.listActiveBanners("invalid-game-id")
            } catch (ex: GamePlatformException) {
                println("GamePlatformException:")
                println("  errorCode:  ${ex.errorCode}")
                println("  message:    ${ex.message}")
                println("  grpcCode:   ${ex.grpcCode}")
                println("  retryable:  ${ex.isRetryable}")
                println("  authError:  ${ex.isAuthError}")
            }

            // ============================================================
            // 14. Logout
            // ============================================================
            println("\n=== Logout ===")
            c.auth.logout()
            println("Logged out successfully")

        } catch (ex: GamePlatformException) {
            println("Fatal error [${ex.errorCode}]: ${ex.message} (gRPC=${ex.grpcCode})")
            if (ex.isRetryable) println("  -> This error is retryable")
            if (ex.isAuthError) println("  -> This is an auth error")
        }
    }
}
