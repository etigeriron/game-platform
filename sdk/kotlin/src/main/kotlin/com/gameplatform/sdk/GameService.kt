package com.gameplatform.sdk

import game.v1.GameServiceGrpcKt
import game.v1.Game.*
import game.v1.gameInitRequest
import game.v1.listActiveBannersRequest
import game.v1.recordBannerClickRequest
import game.v1.listActiveEventsRequest
import game.v1.participateEventRequest
import game.v1.claimEventRewardRequest
import game.v1.registerPushTokenRequest
import game.v1.listProductsRequest
import game.v1.verifyReceiptRequest
import game.v1.trackEventsRequest
import game.v1.redeemCouponRequest
import game.v1.submitScoreRequest
import game.v1.getRankingsRequest
import game.v1.getMyRankRequest
import game.v1.getClientConfigsRequest
import game.v1.unregisterPushTokenRequest
import game.v1.paymentHistoryRequest
import game.v1.listMailboxRequest
import game.v1.readMailRequest
import game.v1.claimMailRequest
import io.grpc.Channel

class GameService internal constructor(
    private val client: GamePlatformClient,
    channel: Channel
) {
    private val stub = GameServiceGrpcKt.GameServiceCoroutineStub(channel)

    suspend fun gameInit(gameId: String, platform: String): GameInitResponse {
        client.log("gameInit gameId=$gameId")
        return withRetry(client.retryOptions) {
            stub.gameInit(gameInitRequest {
                this.gameId = gameId
                this.platform = platform
            })
        }
    }

    suspend fun listActiveBanners(gameId: String, platform: String = ""): List<Banner> {
        client.log("listActiveBanners gameId=$gameId")
        val resp = withRetry(client.retryOptions) {
            stub.listActiveBanners(listActiveBannersRequest {
                this.gameId = gameId
                this.platform = platform
            })
        }
        return resp.bannersList
    }

    suspend fun recordBannerClick(gameId: String, bannerId: String) {
        client.log("recordBannerClick gameId=$gameId bannerId=$bannerId")
        withRetry(client.retryOptions) {
            stub.recordBannerClick(recordBannerClickRequest {
                this.gameId = gameId
                this.bannerId = bannerId
            })
        }
    }

    suspend fun listActiveEvents(gameId: String): List<Event> {
        client.log("listActiveEvents gameId=$gameId")
        val resp = withRetry(client.retryOptions) {
            stub.listActiveEvents(listActiveEventsRequest {
                this.gameId = gameId
            })
        }
        return resp.eventsList
    }

    suspend fun participateEvent(gameId: String, eventId: String): EventParticipation {
        client.log("participateEvent gameId=$gameId eventId=$eventId")
        val resp = withRetry(client.retryOptions) {
            stub.participateEvent(participateEventRequest {
                this.gameId = gameId
                this.eventId = eventId
            })
        }
        return resp.participation
    }

    suspend fun claimEventReward(gameId: String, eventId: String): EventParticipation {
        client.log("claimEventReward gameId=$gameId eventId=$eventId")
        val resp = withRetry(client.retryOptions) {
            stub.claimEventReward(claimEventRewardRequest {
                this.gameId = gameId
                this.eventId = eventId
            })
        }
        return resp.participation
    }

    suspend fun registerPushToken(gameId: String, platform: String, token: String): PushToken {
        client.log("registerPushToken gameId=$gameId platform=$platform")
        return withRetry(client.retryOptions) {
            stub.registerPushToken(registerPushTokenRequest {
                this.gameId = gameId
                this.platform = platform
                this.token = token
            })
        }
    }

    suspend fun listProducts(gameId: String): List<Product> {
        client.log("listProducts gameId=$gameId")
        val resp = withRetry(client.retryOptions) {
            stub.listProducts(listProductsRequest {
                this.gameId = gameId
            })
        }
        return resp.productsList
    }

    suspend fun verifyReceipt(
        gameId: String, store: String, productId: String,
        transactionId: String, receipt: String
    ): Payment {
        client.log("verifyReceipt gameId=$gameId store=$store")
        return withRetry(client.retryOptions) {
            stub.verifyReceipt(verifyReceiptRequest {
                this.gameId = gameId
                this.store = store
                this.productId = productId
                this.transactionId = transactionId
                this.receipt = receipt
            })
        }
    }

    suspend fun trackEvents(gameId: String, events: List<TrackEvent>) {
        client.log("trackEvents gameId=$gameId count=${events.size}")
        withRetry(client.retryOptions) {
            stub.trackEvents(trackEventsRequest {
                this.gameId = gameId
                this.events.addAll(events)
            })
        }
    }

    suspend fun redeemCoupon(gameId: String, code: String): RedeemCouponResponse {
        client.log("redeemCoupon gameId=$gameId code=$code")
        return withRetry(client.retryOptions) {
            stub.redeemCoupon(redeemCouponRequest {
                this.gameId = gameId
                this.code = code
            })
        }
    }

    suspend fun submitScore(gameId: String, leaderboardId: String, score: Double): SubmitScoreResponse {
        client.log("submitScore gameId=$gameId leaderboardId=$leaderboardId")
        return withRetry(client.retryOptions) {
            stub.submitScore(submitScoreRequest {
                this.gameId = gameId
                this.leaderboardId = leaderboardId
                this.score = score
            })
        }
    }

    suspend fun getRankings(
        gameId: String, leaderboardId: String, limit: Int = 100, offset: Int = 0
    ): GetRankingsResponse {
        client.log("getRankings gameId=$gameId leaderboardId=$leaderboardId")
        return withRetry(client.retryOptions) {
            stub.getRankings(getRankingsRequest {
                this.gameId = gameId
                this.leaderboardId = leaderboardId
                this.limit = limit
                this.offset = offset
            })
        }
    }

    suspend fun getMyRank(gameId: String, leaderboardId: String): GetMyRankResponse {
        client.log("getMyRank gameId=$gameId leaderboardId=$leaderboardId")
        return withRetry(client.retryOptions) {
            stub.getMyRank(getMyRankRequest {
                this.gameId = gameId
                this.leaderboardId = leaderboardId
            })
        }
    }

    suspend fun getClientConfigs(gameId: String): ClientConfigResponse {
        client.log("getClientConfigs gameId=$gameId")
        return withRetry(client.retryOptions) {
            stub.getClientConfigs(getClientConfigsRequest {
                this.gameId = gameId
            })
        }
    }

    suspend fun unregisterPushToken(gameId: String) {
        client.log("unregisterPushToken gameId=$gameId")
        withRetry(client.retryOptions) {
            stub.unregisterPushToken(unregisterPushTokenRequest {
                this.gameId = gameId
            })
        }
    }

    suspend fun paymentHistory(gameId: String): List<Payment> {
        client.log("paymentHistory gameId=$gameId")
        val resp = withRetry(client.retryOptions) {
            stub.paymentHistory(paymentHistoryRequest {
                this.gameId = gameId
            })
        }
        return resp.paymentsList
    }

    suspend fun listMailbox(gameId: String): List<MailMessage> {
        client.log("listMailbox gameId=$gameId")
        val resp = withRetry(client.retryOptions) {
            stub.listMailbox(listMailboxRequest {
                this.gameId = gameId
            })
        }
        return resp.mailsList
    }

    suspend fun readMail(gameId: String, mailId: String) {
        client.log("readMail gameId=$gameId mailId=$mailId")
        withRetry(client.retryOptions) {
            stub.readMail(readMailRequest {
                this.gameId = gameId
                this.mailId = mailId
            })
        }
    }

    suspend fun claimMail(gameId: String, mailId: String): MailMessage {
        client.log("claimMail gameId=$gameId mailId=$mailId")
        return withRetry(client.retryOptions) {
            stub.claimMail(claimMailRequest {
                this.gameId = gameId
                this.mailId = mailId
            })
        }
    }
}
