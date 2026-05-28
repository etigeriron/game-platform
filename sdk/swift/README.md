# Game Platform Swift SDK

Swift client SDK for the Game Platform gRPC API. Designed for iOS and macOS with Swift concurrency (async/await), automatic token management, and configurable retry.

## Requirements

- Swift 5.9+
- iOS 13.0+ / macOS 12.0+
- Xcode 15.0+

## Installation

### Swift Package Manager

Add to your `Package.swift`:

```swift
dependencies: [
    .package(url: "https://github.com/lagneid/game-platform-swift-sdk.git", from: "0.1.0"),
]
```

Or in Xcode: File > Add Package Dependencies > Enter the repository URL.

### Dependencies

The SDK depends on:

- [grpc-swift](https://github.com/grpc/grpc-swift) 1.23+
- [swift-protobuf](https://github.com/apple/swift-protobuf) 1.28+

These are declared in `Package.swift` and resolved automatically by SPM.

## Quick Start

```swift
import GamePlatformSDK

let client = GamePlatformClient(host: "localhost", port: 9090, debug: true)

do {
    let tokens = try await client.auth.guestLogin(deviceId: "device-12345")
    print("Logged in! Expires in \(tokens.expiresIn)s")

    let banners = try await client.game.listActiveBanners(gameId: "your-game-id")
    print("Found \(banners.count) banners")

    try await client.auth.logout()
} catch let error as GamePlatformError {
    print("Error [\(error.errorCode)]: \(error.errorMessage)")
} catch {
    print("Unexpected: \(error)")
}
```

## SwiftUI Integration

```swift
import SwiftUI
import GamePlatformSDK

@MainActor
class GameViewModel: ObservableObject {
    @Published var banners: [Game_V1_Banner] = []
    @Published var errorMessage: String?

    private let client = GamePlatformClient(
        host: "your-server",
        port: 9090,
        debug: true,
        retryOptions: RetryOptions(maxRetries: 5)
    )

    func login(deviceId: String) async {
        do {
            let tokens = try await client.auth.guestLogin(deviceId: deviceId)
            banners = try await client.game.listActiveBanners(gameId: "your-game-id")
        } catch let error as GamePlatformError {
            errorMessage = error.errorMessage
        } catch {
            errorMessage = error.localizedDescription
        }
    }
}
```

## Constructor Parameters

```swift
let client = GamePlatformClient(
    host: "localhost",           // Server hostname
    port: 9090,                  // gRPC port (default: 9090)
    useTLS: false,               // Use TLS (default: false)
    debug: false,                // Debug logging (default: false)
    retryOptions: RetryOptions(  // Retry configuration
        maxRetries: 3,
        initialBackoffMs: 200,
        maxBackoffMs: 5000,
        backoffMultiplier: 2.0
    )
)
```

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `host` | `String` | (required) | Server hostname |
| `port` | `Int` | `9090` | gRPC port |
| `useTLS` | `Bool` | `false` | Enable TLS for production |
| `debug` | `Bool` | `false` | Enable debug logging to `print` |
| `retryOptions` | `RetryOptions` | (defaults) | Retry configuration |

## API Reference - AuthServiceWrapper

Access via `client.auth`. All methods are `async throws`.

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `socialLogin` | `provider: String, token: String` | `TokenResult` | Login with Google/Apple |
| `guestLogin` | `deviceId: String` | `TokenResult` | Login with device ID |
| `refreshToken` | (none) | `Void` | Refresh access token |
| `logout` | (none) | `Void` | Invalidate session |

`TokenResult` contains: `accessToken: String`, `refreshToken: String`, `expiresIn: Int64`.

## API Reference - GameServiceWrapper

Access via `client.game`. All methods are `async throws`.

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `gameInit` | `gameId:, platform:` | `Game_V1_GameInitResponse` | Get maintenance, version, settings |
| `listActiveBanners` | `gameId:, platform: = ""` | `[Game_V1_Banner]` | List active banners |
| `recordBannerClick` | `gameId:, bannerId:` | `Void` | Record banner click |
| `listActiveEvents` | `gameId:` | `[Game_V1_Event]` | List active events |
| `participateEvent` | `gameId:, eventId:` | `Game_V1_EventParticipation` | Participate in event |
| `claimEventReward` | `gameId:, eventId:` | `Game_V1_EventParticipation` | Claim event reward |
| `registerPushToken` | `gameId:, platform:, token:` | `Game_V1_PushToken` | Register push token |
| `unregisterPushToken` | `gameId:` | `Void` | Remove push token |
| `listProducts` | `gameId:` | `[Game_V1_Product]` | List products |
| `verifyReceipt` | `gameId:, store:, productId:, transactionId:, receipt:` | `Game_V1_Payment` | Verify purchase receipt |
| `paymentHistory` | `gameId:` | `[Game_V1_Payment]` | Get payment history |
| `trackEvents` | `gameId:, events: [Game_V1_TrackEvent]` | `Void` | Send analytics events |
| `listMailbox` | `gameId:` | `[Game_V1_MailMessage]` | List mailbox messages |
| `readMail` | `gameId:, mailId:` | `Void` | Mark mail as read |
| `claimMail` | `gameId:, mailId:` | `Game_V1_MailMessage` | Claim mail attachments |
| `redeemCoupon` | `gameId:, code:` | `Game_V1_RedeemCouponResponse` | Redeem coupon code |
| `submitScore` | `gameId:, leaderboardId:, score: Double` | `Game_V1_SubmitScoreResponse` | Submit leaderboard score |
| `getRankings` | `gameId:, leaderboardId:, limit: Int32 = 100, offset: Int32 = 0` | `Game_V1_GetRankingsResponse` | Get leaderboard rankings |
| `getMyRank` | `gameId:, leaderboardId:` | `Game_V1_GetMyRankResponse` | Get current user rank |
| `getClientConfigs` | `gameId:` | `Game_V1_ClientConfigResponse` | Get remote configuration |

## Error Handling

```swift
do {
    let banners = try await client.game.listActiveBanners(gameId: "invalid-id")
} catch let error as GamePlatformError {
    print("errorCode:    \(error.errorCode)")
    print("errorMessage: \(error.errorMessage)")
    print("grpcCode:     \(error.grpcCode)")
    print("retryable:    \(error.isRetryable)")
    print("authError:    \(error.isAuthError)")
} catch {
    print("Unexpected: \(error)")
}
```

## Retry Configuration

```swift
public struct RetryOptions {
    public var maxRetries: Int           // Default: 3
    public var initialBackoffMs: Int     // Default: 200
    public var maxBackoffMs: Int         // Default: 5000
    public var backoffMultiplier: Double // Default: 2.0
}
```

Retryable gRPC status codes: `.unavailable`, `.deadlineExceeded`, `.resourceExhausted`.

## iOS / macOS Notes

### Token Attachment

The Swift SDK uses `CallOptions` metadata to attach the Bearer token to each request, rather than a traditional interceptor. The `GamePlatformClient.callOptions()` extension generates call options with the current token:

```swift
extension GamePlatformClient {
    func callOptions() -> CallOptions {
        var options = CallOptions()
        if let token = accessToken {
            options.customMetadata.add(name: "authorization", value: "Bearer \(token)")
        }
        return options
    }
}
```

### NIO Event Loop

The client creates a `MultiThreadedEventLoopGroup` with 1 thread by default. The channel and event loop group are cleaned up in `deinit`.

### App Transport Security

For HTTP (non-TLS) connections during development, add an ATS exception to `Info.plist`:

```xml
<key>NSAppTransportSecurity</key>
<dict>
    <key>NSAllowsArbitraryLoads</key>
    <true/>
</dict>
```

### Weak References

`AuthServiceWrapper` and `GameServiceWrapper` hold a `weak` reference to `GamePlatformClient` to avoid retain cycles. If the client is deallocated, service calls throw an `GamePlatformError` with code `CLIENT_DISPOSED`.

### Cleanup

The client cleans up the gRPC channel and NIO event loop group in `deinit`. No explicit `close()` call is needed, but you should ensure the client is not retained beyond its useful lifetime.
