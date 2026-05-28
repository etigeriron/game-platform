# Game Platform TypeScript SDK

TypeScript client SDK for the Game Platform gRPC API. Supports both Node.js (native gRPC) and browser (gRPC-Web) environments with a unified API.

## Installation

```bash
npm install @game-platform/sdk
```

## Requirements

- Node.js 18+ (for native gRPC transport)
- Browser with `fetch` support (for gRPC-Web transport)
- TypeScript 5.7+

## Quick Start

```typescript
import { GamePlatformClient } from "@game-platform/sdk";

async function main() {
  const client = new GamePlatformClient({
    serverUrl: "http://localhost:51316",
    debug: true,
  });

  const tokens = await client.auth.guestLogin("device-12345");
  console.log(`Logged in! Expires in ${tokens.expiresIn}s`);

  const banners = await client.game.listActiveBanners("your-game-id");
  console.log(`Found ${banners.length} banners`);

  await client.auth.logout();
}

main().catch(console.error);
```

## Client Options

```typescript
const client = new GamePlatformClient({
  serverUrl: "http://localhost:51316",  // Required
  useGrpcWeb: false,                   // Default: false (Node.js gRPC)
  debug: true,                         // Default: false
  retry: {                             // Partial<RetryOptions>
    maxRetries: 5,
    initialBackoffMs: 300,
    maxBackoffMs: 10000,
    backoffMultiplier: 2.0,
  },
});
```

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `serverUrl` | `string` | (required) | gRPC server URL, e.g. `"http://localhost:51316"` |
| `useGrpcWeb` | `boolean` | `false` | Use gRPC-Web transport for browser environments |
| `debug` | `boolean` | `false` | Enable debug logging to `console.log` |
| `retry` | `Partial<RetryOptions>` | (defaults) | Override retry configuration |

## Browser vs Node.js

| Feature | Node.js (`useGrpcWeb: false`) | Browser (`useGrpcWeb: true`) |
|---------|-------------------------------|------------------------------|
| Transport | `@protobuf-ts/grpc-transport` | `@protobuf-ts/grpcweb-transport` |
| Server Port | 51316 (native gRPC) | 51311 (gRPC-Web proxy) |
| Server-side Streaming | Supported | Supported via gRPC-Web |
| Credentials | `ChannelCredentials.createInsecure()` | N/A (fetch-based) |

## API Reference - AuthServiceWrapper

Access via `client.auth`.

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `socialLogin` | `provider: string, token: string` | `Promise<{ accessToken, refreshToken, expiresIn }>` | Login with Google/Apple |
| `guestLogin` | `deviceId: string` | `Promise<{ accessToken, refreshToken, expiresIn }>` | Login with device ID |
| `refreshToken` | (none) | `Promise<void>` | Refresh access token |
| `logout` | (none) | `Promise<void>` | Invalidate session |

## API Reference - GameServiceWrapper

Access via `client.game`.

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `gameInit` | `gameId, platform` | `Promise<GameInitResponse>` | Get maintenance, version, settings |
| `listActiveBanners` | `gameId, platform?` | `Promise<Banner[]>` | List active banners |
| `recordBannerClick` | `gameId, bannerId` | `Promise<void>` | Record a banner click |
| `listActiveEvents` | `gameId` | `Promise<Event[]>` | List active events |
| `participateEvent` | `gameId, eventId` | `Promise<EventParticipation>` | Participate in event |
| `claimEventReward` | `gameId, eventId` | `Promise<EventParticipation>` | Claim event reward |
| `registerPushToken` | `gameId, platform, token` | `Promise<PushToken>` | Register push token |
| `unregisterPushToken` | `gameId` | `Promise<void>` | Remove push token |
| `listProducts` | `gameId` | `Promise<Product[]>` | List products |
| `verifyReceipt` | `gameId, store, productId, transactionId, receipt` | `Promise<Payment>` | Verify purchase receipt |
| `paymentHistory` | `gameId` | `Promise<Payment[]>` | Get payment history |
| `trackEvents` | `gameId, events: TrackEvent[]` | `Promise<void>` | Send analytics events |
| `listMailbox` | `gameId` | `Promise<MailMessage[]>` | List mailbox messages |
| `readMail` | `gameId, mailId` | `Promise<void>` | Mark mail as read |
| `claimMail` | `gameId, mailId` | `Promise<MailMessage>` | Claim mail attachments |
| `redeemCoupon` | `gameId, code` | `Promise<RedeemCouponResponse>` | Redeem coupon code |
| `submitScore` | `gameId, leaderboardId, score` | `Promise<SubmitScoreResponse>` | Submit leaderboard score |
| `getRankings` | `gameId, leaderboardId, limit?, offset?` | `Promise<GetRankingsResponse>` | Get leaderboard rankings |
| `getMyRank` | `gameId, leaderboardId` | `Promise<GetMyRankResponse>` | Get current user rank |
| `getClientConfigs` | `gameId` | `Promise<ClientConfigResponse>` | Get remote configuration |

## Error Handling

```typescript
import { GamePlatformClient, GamePlatformError } from "@game-platform/sdk";

try {
  const banners = await client.game.listActiveBanners("invalid-id");
} catch (err) {
  if (err instanceof GamePlatformError) {
    console.log("errorCode:", err.errorCode);
    console.log("message:  ", err.message);
    console.log("grpcCode: ", err.grpcCode);
    console.log("retryable:", err.isRetryable);
    console.log("authError:", err.isAuthError);
  }
}
```

## Retry Behavior

All GameService and login calls use automatic retry with exponential backoff.

| Parameter | Default | Description |
|-----------|---------|-------------|
| `maxRetries` | 3 | Maximum retry attempts |
| `initialBackoffMs` | 200 | Initial backoff in milliseconds |
| `maxBackoffMs` | 5000 | Maximum backoff in milliseconds |
| `backoffMultiplier` | 2.0 | Backoff multiplier per attempt |
| Jitter | 0-50ms | Random jitter added to each backoff |

Retryable gRPC status codes: `UNAVAILABLE`, `DEADLINE_EXCEEDED`, `RESOURCE_EXHAUSTED`.

## Exports

The package exports the following symbols from `src/index.ts`:

```typescript
export { GamePlatformClient, GamePlatformClientOptions } from "./client";
export { GamePlatformError } from "./errors";
export { AuthServiceWrapper } from "./auth";
export { GameServiceWrapper } from "./game";
export { RetryOptions, defaultRetryOptions } from "./retry";
```

## Token Management

- `client.accessToken` - Current access token (read-only)
- `client.refreshTokenValue` - Current refresh token (read-only)
- `client.isTokenExpired` - Whether the access token has expired
- Tokens are automatically attached to every gRPC call via the auth interceptor
