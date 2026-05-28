# Game Platform Go SDK

Go client SDK for the Game Platform gRPC API. Provides type-safe access to all game services with automatic token management, configurable retry, and structured error handling.

## Installation

```bash
go get github.com/lagneid/game-platform/sdk/go@latest
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    gameplatformsdk "github.com/lagneid/game-platform/sdk/go"
)

func main() {
    ctx := context.Background()

    client, err := gameplatformsdk.NewClient("localhost:51316", gameplatformsdk.WithDebug(true))
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    tokens, err := client.Auth.GuestLogin(ctx, "device-12345")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Logged in! Expires in %ds\n", tokens.ExpiresIn)

    banners, err := client.Game.ListActiveBanners(ctx, "your-game-id", "ios")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Found %d banners\n", len(banners))

    _ = client.Auth.Logout(ctx)
}
```

## Client Options

```go
client, err := gameplatformsdk.NewClient("localhost:51316",
    gameplatformsdk.WithDebug(true),
    gameplatformsdk.WithRetry(gameplatformsdk.RetryOptions{
        MaxRetries:        5,
        InitialBackoff:    300 * time.Millisecond,
        MaxBackoff:        10 * time.Second,
        BackoffMultiplier: 2.0,
    }),
)
```

| Option | Description |
|--------|-------------|
| `WithDebug(bool)` | Enable debug logging to stdout via `log.Printf` |
| `WithRetry(RetryOptions)` | Override default retry configuration |

## API Reference - AuthService

Access via `client.Auth`.

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `SocialLogin` | `ctx context.Context, provider string, token string` | `*TokenResult, error` | Login with Google/Apple OAuth token |
| `GuestLogin` | `ctx context.Context, deviceID string` | `*TokenResult, error` | Login with device ID |
| `RefreshToken` | `ctx context.Context` | `error` | Refresh the access token using stored refresh token |
| `Logout` | `ctx context.Context` | `error` | Invalidate current session and clear tokens |

`TokenResult` contains `AccessToken`, `RefreshToken`, and `ExpiresIn` (seconds).

## API Reference - GameService

Access via `client.Game`.

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `GameInit` | `ctx, gameID, platform string` | `*gamev1.GameInitResponse, error` | Get maintenance status, version info, settings |
| `ListActiveBanners` | `ctx, gameID, platform string` | `[]*gamev1.Banner, error` | List active banners |
| `RecordBannerClick` | `ctx, gameID, bannerID string` | `error` | Record a banner click |
| `ListActiveEvents` | `ctx, gameID string` | `[]*gamev1.Event, error` | List active events |
| `ParticipateEvent` | `ctx, gameID, eventID string` | `*gamev1.EventParticipation, error` | Participate in an event |
| `ClaimEventReward` | `ctx, gameID, eventID string` | `*gamev1.EventParticipation, error` | Claim event reward |
| `RegisterPushToken` | `ctx, gameID, platform, token string` | `*gamev1.PushToken, error` | Register push notification token |
| `UnregisterPushToken` | `ctx, gameID string` | `error` | Remove push notification token |
| `ListProducts` | `ctx, gameID string` | `[]*gamev1.Product, error` | List available products |
| `VerifyReceipt` | `ctx, gameID, store, productID, transactionID, receipt string` | `*gamev1.Payment, error` | Verify a purchase receipt |
| `PaymentHistory` | `ctx, gameID string` | `[]*gamev1.Payment, error` | Get payment history |
| `TrackEvents` | `ctx, gameID string, events []*gamev1.TrackEvent` | `error` | Send analytics events |
| `ListMailbox` | `ctx, gameID string` | `[]*gamev1.MailMessage, error` | List mailbox messages |
| `ReadMail` | `ctx, gameID, mailID string` | `error` | Mark a mail as read |
| `ClaimMail` | `ctx, gameID, mailID string` | `*gamev1.MailMessage, error` | Claim mail attachments |
| `RedeemCoupon` | `ctx, gameID, code string` | `*gamev1.RedeemCouponResponse, error` | Redeem a coupon code |
| `SubmitScore` | `ctx, gameID, leaderboardID string, score float64` | `*gamev1.SubmitScoreResponse, error` | Submit leaderboard score |
| `GetRankings` | `ctx, gameID, leaderboardID string, limit, offset int32` | `*gamev1.GetRankingsResponse, error` | Get leaderboard rankings |
| `GetMyRank` | `ctx, gameID, leaderboardID string` | `*gamev1.GetMyRankResponse, error` | Get current user's rank |
| `GetClientConfigs` | `ctx, gameID string` | `*gamev1.ClientConfigResponse, error` | Get remote configuration |

## Error Handling

All errors from gRPC calls are returned as `*GamePlatformError`:

```go
banners, err := client.Game.ListActiveBanners(ctx, gameID, "")
if err != nil {
    if gpErr, ok := err.(*gameplatformsdk.GamePlatformError); ok {
        fmt.Println("ErrorCode:", gpErr.ErrorCode)
        fmt.Println("Message:  ", gpErr.Message)
        fmt.Println("GRPCCode: ", gpErr.GRPCCode)
        fmt.Println("Retryable:", gpErr.IsRetryable())
        fmt.Println("AuthError:", gpErr.IsAuthError())
    }
}
```

## Retry Behavior

All GameService and AuthService (login only) calls use automatic retry with exponential backoff.

| Parameter | Default | Description |
|-----------|---------|-------------|
| `MaxRetries` | 3 | Maximum number of retry attempts |
| `InitialBackoff` | 200ms | Initial wait before first retry |
| `MaxBackoff` | 5s | Maximum backoff duration |
| `BackoffMultiplier` | 2.0 | Multiplier applied to backoff each attempt |
| Jitter | 0-50ms | Random jitter added to each backoff |

Retryable gRPC status codes: `UNAVAILABLE`, `DEADLINE_EXCEEDED`, `RESOURCE_EXHAUSTED`.

## Authentication Flow

1. Call `client.Auth.GuestLogin()` or `client.Auth.SocialLogin()` to obtain tokens
2. Tokens are stored internally in the `GamePlatformClient`
3. The gRPC unary interceptor automatically attaches the Bearer token to every request
4. Check `client.IsTokenExpired()` to determine if refresh is needed
5. Call `client.Auth.RefreshToken()` to obtain a new access token
6. Call `client.Auth.Logout()` to invalidate the session and clear stored tokens

## Connection Details

- Uses `grpc.WithTransportCredentials(insecure.NewCredentials())` by default (plaintext)
- For production TLS, modify the `NewClient` function or use a custom `grpc.DialOption`
- Module path: `github.com/lagneid/game-platform/sdk/go`
- Generated proto code is imported from `github.com/lagneid/game-platform/gen/go/`
