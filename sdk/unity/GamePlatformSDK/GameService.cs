using System.Collections.Generic;
using System.Linq;
using System.Threading;
using System.Threading.Tasks;
using Grpc.Core;
using GamePlatform.Proto.Game.V1;

namespace GamePlatform.SDK
{
    /// <summary>
    /// Game service wrapper providing access to banners, events, payments, etc.
    /// </summary>
    public class GameService
    {
        private readonly GamePlatformClient _client;
        private readonly GamePlatform.Proto.Game.V1.GameService.GameServiceClient _grpcClient;

        internal GameService(GamePlatformClient client, CallInvoker invoker)
        {
            _client = client;
            _grpcClient = new GamePlatform.Proto.Game.V1.GameService.GameServiceClient(invoker);
        }

        /// <summary>Get game initialization data (maintenance, version, settings).</summary>
        public async Task<GameInitResponse> GameInit(
            string gameId, string platform, CancellationToken ct = default)
        {
            _client.Log($"GameInit gameId={gameId}");
            return await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.GameInitAsync(
                    new GameInitRequest { GameId = gameId, Platform = platform },
                    cancellationToken: ct).ResponseAsync);
        }

        /// <summary>List active banners for a game.</summary>
        public async Task<List<Banner>> ListActiveBanners(
            string gameId, string platform = "", CancellationToken ct = default)
        {
            _client.Log($"ListActiveBanners gameId={gameId}");
            var resp = await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.ListActiveBannersAsync(
                    new ListActiveBannersRequest { GameId = gameId, Platform = platform },
                    cancellationToken: ct).ResponseAsync);
            return resp.Banners.ToList();
        }

        /// <summary>Record a banner click.</summary>
        public async Task RecordBannerClick(
            string gameId, string bannerId, CancellationToken ct = default)
        {
            await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.RecordBannerClickAsync(
                    new RecordBannerClickRequest { GameId = gameId, BannerId = bannerId },
                    cancellationToken: ct).ResponseAsync);
        }

        /// <summary>List active events.</summary>
        public async Task<List<Event>> ListActiveEvents(
            string gameId, CancellationToken ct = default)
        {
            var resp = await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.ListActiveEventsAsync(
                    new ListActiveEventsRequest { GameId = gameId },
                    cancellationToken: ct).ResponseAsync);
            return resp.Events.ToList();
        }

        /// <summary>Participate in an event.</summary>
        public async Task<EventParticipation> ParticipateEvent(
            string gameId, string eventId, CancellationToken ct = default)
        {
            var resp = await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.ParticipateEventAsync(
                    new ParticipateEventRequest { GameId = gameId, EventId = eventId },
                    cancellationToken: ct).ResponseAsync);
            return resp.Participation;
        }

        /// <summary>Claim event reward.</summary>
        public async Task<EventParticipation> ClaimEventReward(
            string gameId, string eventId, CancellationToken ct = default)
        {
            var resp = await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.ClaimEventRewardAsync(
                    new ClaimEventRewardRequest { GameId = gameId, EventId = eventId },
                    cancellationToken: ct).ResponseAsync);
            return resp.Participation;
        }

        /// <summary>Register push notification token.</summary>
        public async Task<PushToken> RegisterPushToken(
            string gameId, string platform, string token, CancellationToken ct = default)
        {
            return await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.RegisterPushTokenAsync(
                    new RegisterPushTokenRequest { GameId = gameId, Platform = platform, Token = token },
                    cancellationToken: ct).ResponseAsync);
        }

        /// <summary>List available products.</summary>
        public async Task<List<Product>> ListProducts(
            string gameId, CancellationToken ct = default)
        {
            var resp = await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.ListProductsAsync(
                    new ListProductsRequest { GameId = gameId },
                    cancellationToken: ct).ResponseAsync);
            return resp.Products.ToList();
        }

        /// <summary>Verify a purchase receipt.</summary>
        public async Task<Payment> VerifyReceipt(
            string gameId, string store, string productId,
            string transactionId, string receipt, CancellationToken ct = default)
        {
            return await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.VerifyReceiptAsync(
                    new VerifyReceiptRequest
                    {
                        GameId = gameId, Store = store, ProductId = productId,
                        TransactionId = transactionId, Receipt = receipt
                    },
                    cancellationToken: ct).ResponseAsync);
        }

        /// <summary>Track analytics events.</summary>
        public async Task TrackEvents(
            string gameId, List<TrackEvent> events, CancellationToken ct = default)
        {
            var req = new TrackEventsRequest { GameId = gameId };
            req.Events.AddRange(events);
            await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.TrackEventsAsync(req, cancellationToken: ct).ResponseAsync);
        }

        /// <summary>Redeem a coupon code.</summary>
        public async Task<RedeemCouponResponse> RedeemCoupon(
            string gameId, string code, CancellationToken ct = default)
        {
            return await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.RedeemCouponAsync(
                    new RedeemCouponRequest { GameId = gameId, Code = code },
                    cancellationToken: ct).ResponseAsync);
        }

        /// <summary>Submit a leaderboard score.</summary>
        public async Task<SubmitScoreResponse> SubmitScore(
            string gameId, string leaderboardId, double score, CancellationToken ct = default)
        {
            return await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.SubmitScoreAsync(
                    new SubmitScoreRequest { GameId = gameId, LeaderboardId = leaderboardId, Score = score },
                    cancellationToken: ct).ResponseAsync);
        }

        /// <summary>Get leaderboard rankings.</summary>
        public async Task<GetRankingsResponse> GetRankings(
            string gameId, string leaderboardId, int limit = 100, int offset = 0,
            CancellationToken ct = default)
        {
            return await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.GetRankingsAsync(
                    new GetRankingsRequest
                    {
                        GameId = gameId, LeaderboardId = leaderboardId,
                        Limit = limit, Offset = offset
                    },
                    cancellationToken: ct).ResponseAsync);
        }

        /// <summary>Get the current user's rank.</summary>
        public async Task<GetMyRankResponse> GetMyRank(
            string gameId, string leaderboardId, CancellationToken ct = default)
        {
            return await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.GetMyRankAsync(
                    new GetMyRankRequest { GameId = gameId, LeaderboardId = leaderboardId },
                    cancellationToken: ct).ResponseAsync);
        }

        /// <summary>Get remote configuration for the game.</summary>
        public async Task<ClientConfigResponse> GetClientConfigs(
            string gameId, CancellationToken ct = default)
        {
            return await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.GetClientConfigsAsync(
                    new GetClientConfigsRequest { GameId = gameId },
                    cancellationToken: ct).ResponseAsync);
        }

        /// <summary>Unregister push notification token.</summary>
        public async Task UnregisterPushToken(
            string gameId, CancellationToken ct = default)
        {
            await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.UnregisterPushTokenAsync(
                    new UnregisterPushTokenRequest { GameId = gameId },
                    cancellationToken: ct).ResponseAsync);
        }

        /// <summary>Get payment history.</summary>
        public async Task<List<Payment>> PaymentHistory(
            string gameId, CancellationToken ct = default)
        {
            var resp = await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.PaymentHistoryAsync(
                    new PaymentHistoryRequest { GameId = gameId },
                    cancellationToken: ct).ResponseAsync);
            return resp.Payments.ToList();
        }

        /// <summary>List mailbox messages.</summary>
        public async Task<List<MailMessage>> ListMailbox(
            string gameId, CancellationToken ct = default)
        {
            var resp = await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.ListMailboxAsync(
                    new ListMailboxRequest { GameId = gameId },
                    cancellationToken: ct).ResponseAsync);
            return resp.Mails.ToList();
        }

        /// <summary>Mark a mail as read.</summary>
        public async Task ReadMail(
            string gameId, string mailId, CancellationToken ct = default)
        {
            await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.ReadMailAsync(
                    new ReadMailRequest { GameId = gameId, MailId = mailId },
                    cancellationToken: ct).ResponseAsync);
        }

        /// <summary>Claim a mail's attachments.</summary>
        public async Task<MailMessage> ClaimMail(
            string gameId, string mailId, CancellationToken ct = default)
        {
            return await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.ClaimMailAsync(
                    new ClaimMailRequest { GameId = gameId, MailId = mailId },
                    cancellationToken: ct).ResponseAsync);
        }
    }
}
