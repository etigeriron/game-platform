using System;
using System.Collections.Generic;
using System.Threading.Tasks;
using GamePlatform.SDK;
using GamePlatform.Proto.Game.V1;

namespace GamePlatform.Example
{
    public class Example
    {
        private const string GameId = "your-game-id";

        public static async Task Main()
        {
            // ============================================================
            // 1. Initialize client with options
            // ============================================================
            using var client = new GamePlatformClient("http://localhost:51316");
            client.DebugLogging = true;
            client.RetryPolicy = new RetryPolicy
            {
                MaxRetries = 3,
                InitialBackoff = TimeSpan.FromMilliseconds(200),
                MaxBackoff = TimeSpan.FromSeconds(5),
                BackoffMultiplier = 2.0,
            };

            try
            {
                // ============================================================
                // 2. Authentication
                // ============================================================
                Console.WriteLine("\n=== Authentication ===");

                var tokens = await client.Auth.GuestLogin("device-example-12345");
                Console.WriteLine($"Logged in! Access token expires in {tokens.ExpiresIn}s");
                Console.WriteLine($"Token expired? {client.IsTokenExpired}");

                try
                {
                    await client.Auth.RefreshToken();
                    Console.WriteLine("Token refreshed successfully");
                }
                catch (GamePlatformException ex)
                {
                    Console.WriteLine($"Token refresh: {ex.Message}");
                }

                // ============================================================
                // 3. Game Init
                // ============================================================
                Console.WriteLine("\n=== Game Init ===");
                try
                {
                    var initResp = await client.Game.GameInit(GameId, "ios");
                    if (initResp.Maintenance != null)
                        Console.WriteLine($"Maintenance: {initResp.Maintenance.Status}");
                    if (initResp.Version != null)
                        Console.WriteLine($"Version: {initResp.Version.Version_} (min: {initResp.Version.MinVersion})");
                }
                catch (GamePlatformException ex)
                {
                    Console.WriteLine($"GameInit error: {ex.Message}");
                }

                // ============================================================
                // 4. Banners
                // ============================================================
                Console.WriteLine("\n=== Banners ===");
                try
                {
                    var banners = await client.Game.ListActiveBanners(GameId, "ios");
                    Console.WriteLine($"Found {banners.Count} active banners");
                    foreach (var b in banners)
                    {
                        Console.WriteLine($"  - [{b.Position}] {b.Title} -> {b.LinkUrl}");
                    }
                    if (banners.Count > 0)
                    {
                        await client.Game.RecordBannerClick(GameId, banners[0].Id);
                        Console.WriteLine($"  Clicked banner: {banners[0].Title}");
                    }
                }
                catch (GamePlatformException ex)
                {
                    Console.WriteLine($"Banners error: {ex.Message}");
                }

                // ============================================================
                // 5. Events
                // ============================================================
                Console.WriteLine("\n=== Events ===");
                try
                {
                    var events = await client.Game.ListActiveEvents(GameId);
                    Console.WriteLine($"Found {events.Count} active events");
                    foreach (var e in events)
                    {
                        Console.WriteLine($"  - [{e.EventType}] {e.Title} ({e.Status})");
                    }
                    if (events.Count > 0)
                    {
                        try
                        {
                            var p = await client.Game.ParticipateEvent(GameId, events[0].Id);
                            Console.WriteLine($"  Participated! Rewarded: {p.Rewarded}");
                        }
                        catch (GamePlatformException ex) { Console.WriteLine($"  Participate error: {ex.Message}"); }

                        try
                        {
                            var claim = await client.Game.ClaimEventReward(GameId, events[0].Id);
                            Console.WriteLine($"  Claimed! Rewarded: {claim.Rewarded}");
                        }
                        catch (GamePlatformException ex) { Console.WriteLine($"  Claim error: {ex.Message}"); }
                    }
                }
                catch (GamePlatformException ex)
                {
                    Console.WriteLine($"Events error: {ex.Message}");
                }

                // ============================================================
                // 6. Push Token
                // ============================================================
                Console.WriteLine("\n=== Push Token ===");
                try
                {
                    var pushToken = await client.Game.RegisterPushToken(GameId, "ios", "example-fcm-token-abc123");
                    Console.WriteLine($"Push token registered: {pushToken.Id} (active: {pushToken.IsActive})");
                }
                catch (GamePlatformException ex) { Console.WriteLine($"Register push error: {ex.Message}"); }

                try
                {
                    await client.Game.UnregisterPushToken(GameId);
                    Console.WriteLine("Push token unregistered");
                }
                catch (GamePlatformException ex) { Console.WriteLine($"Unregister push error: {ex.Message}"); }

                // ============================================================
                // 7. Products & Payments
                // ============================================================
                Console.WriteLine("\n=== Products & Payments ===");
                try
                {
                    var products = await client.Game.ListProducts(GameId);
                    Console.WriteLine($"Found {products.Count} products");
                    foreach (var p in products)
                    {
                        Console.WriteLine($"  - {p.Name}: {p.ProductType} {p.Price:F2} {p.Currency}");
                    }
                }
                catch (GamePlatformException ex) { Console.WriteLine($"Products error: {ex.Message}"); }

                try
                {
                    await client.Game.VerifyReceipt(GameId, "apple", "product-1", "tx-123", "receipt-data");
                }
                catch (GamePlatformException ex)
                {
                    Console.WriteLine($"VerifyReceipt (expected error with test data): {ex.Message}");
                }

                try
                {
                    var payments = await client.Game.PaymentHistory(GameId);
                    Console.WriteLine($"Found {payments.Count} payments");
                }
                catch (GamePlatformException ex) { Console.WriteLine($"Payment history error: {ex.Message}"); }

                // ============================================================
                // 8. Analytics
                // ============================================================
                Console.WriteLine("\n=== Analytics ===");
                try
                {
                    var trackEvents = new List<TrackEvent>
                    {
                        new TrackEvent
                        {
                            EventName = "level_complete",
                            SessionId = "session-abc",
                            Platform = "ios",
                            AppVersion = "1.2.0",
                        },
                        new TrackEvent
                        {
                            EventName = "item_purchase",
                            Platform = "ios",
                            AppVersion = "1.2.0",
                        },
                    };
                    await client.Game.TrackEvents(GameId, trackEvents);
                    Console.WriteLine("Analytics events sent successfully");
                }
                catch (GamePlatformException ex) { Console.WriteLine($"TrackEvents error: {ex.Message}"); }

                // ============================================================
                // 9. Mail
                // ============================================================
                Console.WriteLine("\n=== Mail ===");
                try
                {
                    var mails = await client.Game.ListMailbox(GameId);
                    Console.WriteLine($"Found {mails.Count} mails");
                    foreach (var m in mails)
                    {
                        Console.WriteLine($"  - {m.Title}: {m.SenderType}");
                    }
                    if (mails.Count > 0)
                    {
                        await client.Game.ReadMail(GameId, mails[0].Id);
                        var claimed = await client.Game.ClaimMail(GameId, mails[0].Id);
                        Console.WriteLine($"  Claimed mail: {claimed.Title}");
                    }
                }
                catch (GamePlatformException ex) { Console.WriteLine($"Mail error: {ex.Message}"); }

                // ============================================================
                // 10. Coupon
                // ============================================================
                Console.WriteLine("\n=== Coupon ===");
                try
                {
                    var couponResp = await client.Game.RedeemCoupon(GameId, "WELCOME2025");
                    Console.WriteLine($"Coupon redeemed! ID: {couponResp.CouponId}, Rewards: {couponResp.Rewards.Count}");
                }
                catch (GamePlatformException ex)
                {
                    Console.WriteLine($"RedeemCoupon error (expected if invalid): {ex.Message}");
                }

                // ============================================================
                // 11. Leaderboard
                // ============================================================
                Console.WriteLine("\n=== Leaderboard ===");
                var leaderboardId = "weekly-score";

                try
                {
                    var scoreResp = await client.Game.SubmitScore(GameId, leaderboardId, 9500.0);
                    Console.WriteLine($"Score submitted! Rank: {scoreResp.Rank}");
                }
                catch (GamePlatformException ex) { Console.WriteLine($"SubmitScore error: {ex.Message}"); }

                try
                {
                    var rankings = await client.Game.GetRankings(GameId, leaderboardId, 10, 0);
                    Console.WriteLine($"Top {rankings.Entries.Count} rankings (total: {rankings.Total})");
                    foreach (var entry in rankings.Entries)
                    {
                        Console.WriteLine($"  #{entry.Rank} - User: {entry.UserId}, Score: {entry.Score:F0}");
                    }
                }
                catch (GamePlatformException ex) { Console.WriteLine($"GetRankings error: {ex.Message}"); }

                try
                {
                    var myRank = await client.Game.GetMyRank(GameId, leaderboardId);
                    Console.WriteLine($"My rank: #{myRank.Rank} (score: {myRank.Score:F0})");
                }
                catch (GamePlatformException ex) { Console.WriteLine($"GetMyRank error: {ex.Message}"); }

                // ============================================================
                // 12. Remote Config
                // ============================================================
                Console.WriteLine("\n=== Remote Config ===");
                try
                {
                    var configs = await client.Game.GetClientConfigs(GameId);
                    Console.WriteLine($"Config version: {configs.Version}, {configs.Configs.Count} entries");
                    foreach (var c in configs.Configs)
                    {
                        Console.WriteLine($"  {c.Key} = {c.Value} ({c.ValueType})");
                    }
                }
                catch (GamePlatformException ex) { Console.WriteLine($"GetClientConfigs error: {ex.Message}"); }

                // ============================================================
                // 13. Error Handling Patterns
                // ============================================================
                Console.WriteLine("\n=== Error Handling ===");
                try
                {
                    await client.Game.ListActiveBanners("invalid-game-id");
                }
                catch (GamePlatformException ex)
                {
                    Console.WriteLine("GamePlatformException:");
                    Console.WriteLine($"  ErrorCode:  {ex.ErrorCode}");
                    Console.WriteLine($"  Message:    {ex.Message}");
                    Console.WriteLine($"  GrpcCode:   {ex.GrpcCode}");
                    Console.WriteLine($"  Retryable:  {ex.IsRetryable}");
                    Console.WriteLine($"  AuthError:  {ex.IsAuthError}");
                }

                // ============================================================
                // 14. Logout
                // ============================================================
                Console.WriteLine("\n=== Logout ===");
                await client.Auth.Logout();
                Console.WriteLine("Logged out successfully");
            }
            catch (GamePlatformException ex)
            {
                Console.WriteLine($"Fatal error [{ex.ErrorCode}]: {ex.Message} (gRPC={ex.GrpcCode})");
                if (ex.IsRetryable) Console.WriteLine("  -> This error is retryable");
                if (ex.IsAuthError) Console.WriteLine("  -> This is an auth error");
            }
        }
    }
}
