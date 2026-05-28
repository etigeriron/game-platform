import Foundation
import GRPC

/// Game service wrapper providing access to banners, events, payments, etc.
public final class GameServiceWrapper {
    private weak var client: GamePlatformClient?
    private let stub: Game_V1_GameServiceNIOClient

    init(client: GamePlatformClient, channel: GRPCChannel) {
        self.client = client
        self.stub = Game_V1_GameServiceNIOClient(channel: channel)
    }

    /// Get game initialization data (maintenance, version, settings).
    public func gameInit(gameId: String, platform: String) async throws -> Game_V1_GameInitResponse {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("gameInit gameId=\(gameId)")
        var request = Game_V1_GameInitRequest()
        request.gameID = gameId
        request.platform = platform
        return try await withRetry(opts: client.retryOptions) {
            try await self.stub.gameInit(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// List active banners for a game.
    public func listActiveBanners(gameId: String, platform: String = "") async throws -> [Game_V1_Banner] {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("listActiveBanners gameId=\(gameId)")
        var request = Game_V1_ListActiveBannersRequest()
        request.gameID = gameId
        request.platform = platform
        let resp = try await withRetry(opts: client.retryOptions) {
            try await self.stub.listActiveBanners(request, callOptions: client.callOptions()).response.get()
        }
        return resp.banners
    }

    /// Record a banner click.
    public func recordBannerClick(gameId: String, bannerId: String) async throws {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("recordBannerClick gameId=\(gameId) bannerId=\(bannerId)")
        var request = Game_V1_RecordBannerClickRequest()
        request.gameID = gameId
        request.bannerID = bannerId
        _ = try await withRetry(opts: client.retryOptions) {
            try await self.stub.recordBannerClick(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// List active events.
    public func listActiveEvents(gameId: String) async throws -> [Game_V1_Event] {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("listActiveEvents gameId=\(gameId)")
        var request = Game_V1_ListActiveEventsRequest()
        request.gameID = gameId
        let resp = try await withRetry(opts: client.retryOptions) {
            try await self.stub.listActiveEvents(request, callOptions: client.callOptions()).response.get()
        }
        return resp.events
    }

    /// Participate in an event.
    public func participateEvent(gameId: String, eventId: String) async throws -> Game_V1_EventParticipation {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("participateEvent gameId=\(gameId) eventId=\(eventId)")
        var request = Game_V1_ParticipateEventRequest()
        request.gameID = gameId
        request.eventID = eventId
        let resp = try await withRetry(opts: client.retryOptions) {
            try await self.stub.participateEvent(request, callOptions: client.callOptions()).response.get()
        }
        return resp.participation
    }

    /// Claim event reward.
    public func claimEventReward(gameId: String, eventId: String) async throws -> Game_V1_EventParticipation {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("claimEventReward gameId=\(gameId) eventId=\(eventId)")
        var request = Game_V1_ClaimEventRewardRequest()
        request.gameID = gameId
        request.eventID = eventId
        let resp = try await withRetry(opts: client.retryOptions) {
            try await self.stub.claimEventReward(request, callOptions: client.callOptions()).response.get()
        }
        return resp.participation
    }

    /// Register push notification token.
    public func registerPushToken(gameId: String, platform: String, token: String) async throws -> Game_V1_PushToken {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("registerPushToken gameId=\(gameId) platform=\(platform)")
        var request = Game_V1_RegisterPushTokenRequest()
        request.gameID = gameId
        request.platform = platform
        request.token = token
        return try await withRetry(opts: client.retryOptions) {
            try await self.stub.registerPushToken(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// Unregister push notification token.
    public func unregisterPushToken(gameId: String) async throws {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("unregisterPushToken gameId=\(gameId)")
        var request = Game_V1_UnregisterPushTokenRequest()
        request.gameID = gameId
        _ = try await withRetry(opts: client.retryOptions) {
            try await self.stub.unregisterPushToken(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// List available products.
    public func listProducts(gameId: String) async throws -> [Game_V1_Product] {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("listProducts gameId=\(gameId)")
        var request = Game_V1_ListProductsRequest()
        request.gameID = gameId
        let resp = try await withRetry(opts: client.retryOptions) {
            try await self.stub.listProducts(request, callOptions: client.callOptions()).response.get()
        }
        return resp.products
    }

    /// Verify a purchase receipt.
    public func verifyReceipt(gameId: String, store: String, productId: String, transactionId: String, receipt: String) async throws -> Game_V1_Payment {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("verifyReceipt gameId=\(gameId) store=\(store)")
        var request = Game_V1_VerifyReceiptRequest()
        request.gameID = gameId
        request.store = store
        request.productID = productId
        request.transactionID = transactionId
        request.receipt = receipt
        return try await withRetry(opts: client.retryOptions) {
            try await self.stub.verifyReceipt(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// Get payment history.
    public func paymentHistory(gameId: String) async throws -> [Game_V1_Payment] {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("paymentHistory gameId=\(gameId)")
        var request = Game_V1_PaymentHistoryRequest()
        request.gameID = gameId
        let resp = try await withRetry(opts: client.retryOptions) {
            try await self.stub.paymentHistory(request, callOptions: client.callOptions()).response.get()
        }
        return resp.payments
    }

    /// Track analytics events.
    public func trackEvents(gameId: String, events: [Game_V1_TrackEvent]) async throws {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("trackEvents gameId=\(gameId) count=\(events.count)")
        var request = Game_V1_TrackEventsRequest()
        request.gameID = gameId
        request.events = events
        _ = try await withRetry(opts: client.retryOptions) {
            try await self.stub.trackEvents(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// List mailbox messages.
    public func listMailbox(gameId: String) async throws -> [Game_V1_MailMessage] {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("listMailbox gameId=\(gameId)")
        var request = Game_V1_ListMailboxRequest()
        request.gameID = gameId
        let resp = try await withRetry(opts: client.retryOptions) {
            try await self.stub.listMailbox(request, callOptions: client.callOptions()).response.get()
        }
        return resp.mails
    }

    /// Mark a mail as read.
    public func readMail(gameId: String, mailId: String) async throws {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("readMail gameId=\(gameId) mailId=\(mailId)")
        var request = Game_V1_ReadMailRequest()
        request.gameID = gameId
        request.mailID = mailId
        _ = try await withRetry(opts: client.retryOptions) {
            try await self.stub.readMail(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// Claim a mail's attachments.
    public func claimMail(gameId: String, mailId: String) async throws -> Game_V1_MailMessage {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("claimMail gameId=\(gameId) mailId=\(mailId)")
        var request = Game_V1_ClaimMailRequest()
        request.gameID = gameId
        request.mailID = mailId
        return try await withRetry(opts: client.retryOptions) {
            try await self.stub.claimMail(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// Redeem a coupon code.
    public func redeemCoupon(gameId: String, code: String) async throws -> Game_V1_RedeemCouponResponse {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("redeemCoupon gameId=\(gameId) code=\(code)")
        var request = Game_V1_RedeemCouponRequest()
        request.gameID = gameId
        request.code = code
        return try await withRetry(opts: client.retryOptions) {
            try await self.stub.redeemCoupon(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// Submit a leaderboard score.
    public func submitScore(gameId: String, leaderboardId: String, score: Double) async throws -> Game_V1_SubmitScoreResponse {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("submitScore gameId=\(gameId) leaderboardId=\(leaderboardId)")
        var request = Game_V1_SubmitScoreRequest()
        request.gameID = gameId
        request.leaderboardID = leaderboardId
        request.score = score
        return try await withRetry(opts: client.retryOptions) {
            try await self.stub.submitScore(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// Get leaderboard rankings.
    public func getRankings(gameId: String, leaderboardId: String, limit: Int32 = 100, offset: Int32 = 0) async throws -> Game_V1_GetRankingsResponse {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("getRankings gameId=\(gameId) leaderboardId=\(leaderboardId)")
        var request = Game_V1_GetRankingsRequest()
        request.gameID = gameId
        request.leaderboardID = leaderboardId
        request.limit = limit
        request.offset = offset
        return try await withRetry(opts: client.retryOptions) {
            try await self.stub.getRankings(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// Get the current user's rank.
    public func getMyRank(gameId: String, leaderboardId: String) async throws -> Game_V1_GetMyRankResponse {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("getMyRank gameId=\(gameId) leaderboardId=\(leaderboardId)")
        var request = Game_V1_GetMyRankRequest()
        request.gameID = gameId
        request.leaderboardID = leaderboardId
        return try await withRetry(opts: client.retryOptions) {
            try await self.stub.getMyRank(request, callOptions: client.callOptions()).response.get()
        }
    }

    /// Get remote configuration for the game.
    public func getClientConfigs(gameId: String) async throws -> Game_V1_ClientConfigResponse {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("getClientConfigs gameId=\(gameId)")
        var request = Game_V1_GetClientConfigsRequest()
        request.gameID = gameId
        return try await withRetry(opts: client.retryOptions) {
            try await self.stub.getClientConfigs(request, callOptions: client.callOptions()).response.get()
        }
    }
}
