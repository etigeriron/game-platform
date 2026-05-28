import { GamePlatformClient, GamePlatformError } from "../src";
import { TrackEvent } from "../src/generated/game/v1/game";
import { Struct } from "../src/generated/google/protobuf/struct";

const gameId = "your-game-id";

async function main() {
  // ============================================================
  // 1. Initialize client with options
  // ============================================================
  const client = new GamePlatformClient({
    serverUrl: "http://localhost:51316",
    debug: true,
    retry: {
      maxRetries: 3,
      initialBackoffMs: 200,
      maxBackoffMs: 5000,
      backoffMultiplier: 2.0,
    },
  });

  try {
    // ============================================================
    // 2. Authentication
    // ============================================================
    console.log("\n=== Authentication ===");

    // Guest login
    const tokens = await client.auth.guestLogin("device-example-12345");
    console.log(`Logged in! Access token expires in ${tokens.expiresIn}s`);
    console.log(`Token expired? ${client.isTokenExpired}`);

    // Token refresh
    try {
      await client.auth.refreshToken();
      console.log("Token refreshed successfully");
    } catch (err) {
      console.log(`Token refresh: ${err}`);
    }

    // ============================================================
    // 3. Game Init
    // ============================================================
    console.log("\n=== Game Init ===");
    try {
      const initResp = await client.game.gameInit(gameId, "ios");
      if (initResp.maintenance) {
        console.log(`Maintenance: ${initResp.maintenance.status}`);
      }
      if (initResp.version) {
        console.log(`Version: ${initResp.version.version} (min: ${initResp.version.minVersion})`);
      }
    } catch (err) {
      console.log(`GameInit error: ${err}`);
    }

    // ============================================================
    // 4. Banners
    // ============================================================
    console.log("\n=== Banners ===");
    try {
      const banners = await client.game.listActiveBanners(gameId, "ios");
      console.log(`Found ${banners.length} active banners`);
      for (const b of banners) {
        console.log(`  - [${b.position}] ${b.title} -> ${b.linkUrl}`);
      }
      if (banners.length > 0) {
        await client.game.recordBannerClick(gameId, banners[0].id);
        console.log(`  Clicked banner: ${banners[0].title}`);
      }
    } catch (err) {
      console.log(`Banners error: ${err}`);
    }

    // ============================================================
    // 5. Events
    // ============================================================
    console.log("\n=== Events ===");
    try {
      const events = await client.game.listActiveEvents(gameId);
      console.log(`Found ${events.length} active events`);
      for (const e of events) {
        console.log(`  - [${e.eventType}] ${e.title} (${e.status})`);
      }
      if (events.length > 0) {
        try {
          const p = await client.game.participateEvent(gameId, events[0].id);
          console.log(`  Participated! Rewarded: ${p.rewarded}`);
        } catch (err) {
          console.log(`  Participate error: ${err}`);
        }
        try {
          const claim = await client.game.claimEventReward(gameId, events[0].id);
          console.log(`  Claimed! Rewarded: ${claim.rewarded}`);
        } catch (err) {
          console.log(`  Claim error: ${err}`);
        }
      }
    } catch (err) {
      console.log(`Events error: ${err}`);
    }

    // ============================================================
    // 6. Push Token
    // ============================================================
    console.log("\n=== Push Token ===");
    try {
      const pushToken = await client.game.registerPushToken(gameId, "ios", "example-fcm-token-abc123");
      console.log(`Push token registered: ${pushToken.id} (active: ${pushToken.isActive})`);
    } catch (err) {
      console.log(`Register push error: ${err}`);
    }

    try {
      await client.game.unregisterPushToken(gameId);
      console.log("Push token unregistered");
    } catch (err) {
      console.log(`Unregister push error: ${err}`);
    }

    // ============================================================
    // 7. Products & Payments
    // ============================================================
    console.log("\n=== Products & Payments ===");
    try {
      const products = await client.game.listProducts(gameId);
      console.log(`Found ${products.length} products`);
      for (const p of products) {
        console.log(`  - ${p.name}: ${p.productType} ${p.price} ${p.currency}`);
      }
    } catch (err) {
      console.log(`Products error: ${err}`);
    }

    try {
      await client.game.verifyReceipt(gameId, "apple", "product-1", "tx-123", "receipt-data");
    } catch (err) {
      console.log(`VerifyReceipt (expected error with test data): ${err}`);
    }

    try {
      const payments = await client.game.paymentHistory(gameId);
      console.log(`Found ${payments.length} payments`);
    } catch (err) {
      console.log(`Payment history error: ${err}`);
    }

    // ============================================================
    // 8. Analytics
    // ============================================================
    console.log("\n=== Analytics ===");
    try {
      const trackEvents: TrackEvent[] = [
        {
          eventName: "level_complete",
          properties: Struct.fromJson({ level: 5, score: 1200 }),
          sessionId: "session-abc",
          platform: "ios",
          appVersion: "1.2.0",
        },
        {
          eventName: "item_purchase",
          properties: undefined,
          sessionId: "",
          platform: "ios",
          appVersion: "1.2.0",
        },
      ];
      await client.game.trackEvents(gameId, trackEvents);
      console.log("Analytics events sent successfully");
    } catch (err) {
      console.log(`TrackEvents error: ${err}`);
    }

    // ============================================================
    // 9. Mail
    // ============================================================
    console.log("\n=== Mail ===");
    try {
      const mails = await client.game.listMailbox(gameId);
      console.log(`Found ${mails.length} mails`);
      for (const m of mails) {
        console.log(`  - ${m.title}: ${m.senderType}`);
      }
      if (mails.length > 0) {
        await client.game.readMail(gameId, mails[0].id);
        const claimed = await client.game.claimMail(gameId, mails[0].id);
        console.log(`  Claimed mail: ${claimed.title}`);
      }
    } catch (err) {
      console.log(`Mail error: ${err}`);
    }

    // ============================================================
    // 10. Coupon
    // ============================================================
    console.log("\n=== Coupon ===");
    try {
      const couponResp = await client.game.redeemCoupon(gameId, "WELCOME2025");
      console.log(`Coupon redeemed! ID: ${couponResp.couponId}, Rewards: ${couponResp.rewards.length}`);
    } catch (err) {
      console.log(`RedeemCoupon error (expected if invalid): ${err}`);
    }

    // ============================================================
    // 11. Leaderboard
    // ============================================================
    console.log("\n=== Leaderboard ===");
    const leaderboardId = "weekly-score";

    try {
      const scoreResp = await client.game.submitScore(gameId, leaderboardId, 9500.0);
      console.log(`Score submitted! Rank: ${scoreResp.rank}`);
    } catch (err) {
      console.log(`SubmitScore error: ${err}`);
    }

    try {
      const rankings = await client.game.getRankings(gameId, leaderboardId, 10, 0);
      console.log(`Top ${rankings.entries.length} rankings (total: ${rankings.total})`);
      for (const entry of rankings.entries) {
        console.log(`  #${entry.rank} - User: ${entry.userId}, Score: ${entry.score}`);
      }
    } catch (err) {
      console.log(`GetRankings error: ${err}`);
    }

    try {
      const myRank = await client.game.getMyRank(gameId, leaderboardId);
      console.log(`My rank: #${myRank.rank} (score: ${myRank.score})`);
    } catch (err) {
      console.log(`GetMyRank error: ${err}`);
    }

    // ============================================================
    // 12. Remote Config
    // ============================================================
    console.log("\n=== Remote Config ===");
    try {
      const configs = await client.game.getClientConfigs(gameId);
      console.log(`Config version: ${configs.version}, ${configs.configs.length} entries`);
      for (const c of configs.configs) {
        console.log(`  ${c.key} = ${c.value} (${c.valueType})`);
      }
    } catch (err) {
      console.log(`GetClientConfigs error: ${err}`);
    }

    // ============================================================
    // 13. Error Handling Patterns
    // ============================================================
    console.log("\n=== Error Handling ===");
    try {
      await client.game.listActiveBanners("invalid-game-id");
    } catch (err) {
      if (err instanceof GamePlatformError) {
        console.log("GamePlatformError:");
        console.log(`  errorCode:  ${err.errorCode}`);
        console.log(`  message:    ${err.message}`);
        console.log(`  grpcCode:   ${err.grpcCode}`);
        console.log(`  retryable:  ${err.isRetryable}`);
        console.log(`  authError:  ${err.isAuthError}`);
      }
    }

    // ============================================================
    // 14. Logout
    // ============================================================
    console.log("\n=== Logout ===");
    await client.auth.logout();
    console.log("Logged out successfully");
  } catch (err: unknown) {
    if (err instanceof GamePlatformError) {
      console.error(`GamePlatformError [${err.errorCode}]: ${err.message} (gRPC=${err.grpcCode})`);
      if (err.isRetryable) console.error("  -> This error is retryable");
      if (err.isAuthError) console.error("  -> This is an auth error");
    } else {
      throw err;
    }
  }
}

main().catch(console.error);
