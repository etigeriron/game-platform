# Game Platform Unity SDK

C# client SDK for the Game Platform gRPC API, designed for Unity (iOS, Android, WebGL). Provides async/await API with automatic token management, retry, and structured error handling.

## Requirements

- Unity 2021.3 LTS or later
- .NET Standard 2.1 / .NET Framework compatibility
- NuGet packages: `Grpc.Net.Client`, `Google.Protobuf`, `Grpc.Core`

## Installation

### Option A: Unity Package Manager + NuGetForUnity

1. Install [NuGetForUnity](https://github.com/GlitchEnzo/NuGetForUnity)
2. Open NuGet Package Manager in Unity (menu: NuGet > Manage NuGet Packages)
3. Install `Grpc.Net.Client` and `Google.Protobuf`
4. Copy the `GamePlatformSDK/` folder into your Unity project's `Assets/Plugins/GamePlatformSDK/`

### Option B: Manual

1. Copy the `GamePlatformSDK/` directory into `Assets/Plugins/GamePlatformSDK/`
2. Download gRPC and Protobuf DLLs manually and place them in `Assets/Plugins/`
3. Ensure the `GamePlatformSDK.asmdef` references are correct

## Quick Start

```csharp
using GamePlatform.SDK;

var client = new GamePlatformClient("http://localhost:51316");
client.DebugLogging = true;

var tokens = await client.Auth.GuestLogin("device-12345");
Console.WriteLine($"Logged in! Expires in {tokens.ExpiresIn}s");

var banners = await client.Game.ListActiveBanners("your-game-id");
Console.WriteLine($"Found {banners.Count} banners");

await client.Auth.Logout();
client.Dispose();
```

## Unity MonoBehaviour Integration

```csharp
using UnityEngine;
using GamePlatform.SDK;

public class GameManager : MonoBehaviour
{
    private GamePlatformClient _client;

    void Awake()
    {
        _client = new GamePlatformClient("http://your-server:51316");
        _client.DebugLogging = true;
    }

    public async void Login()
    {
        try
        {
            var tokens = await _client.Auth.GuestLogin(SystemInfo.deviceUniqueIdentifier);
            Debug.Log($"Logged in! Token expires in {tokens.ExpiresIn}s");

            var banners = await _client.Game.ListActiveBanners("your-game-id");
            Debug.Log($"Found {banners.Count} active banners");
        }
        catch (GamePlatformException ex)
        {
            Debug.LogError($"Error [{ex.ErrorCode}]: {ex.Message}");
        }
    }

    void OnDestroy()
    {
        _client?.Dispose();
    }
}
```

## Client Configuration

```csharp
var client = new GamePlatformClient("http://localhost:51316");
client.DebugLogging = true;
client.RetryPolicy = new RetryPolicy
{
    MaxRetries = 5,
    InitialBackoff = TimeSpan.FromMilliseconds(300),
    MaxBackoff = TimeSpan.FromSeconds(10),
    BackoffMultiplier = 2.0,
};
```

| Property | Type | Default | Description |
|----------|------|---------|-------------|
| `DebugLogging` | `bool` | `false` | Enable debug logs (`UnityEngine.Debug.Log` in Unity, `Console.WriteLine` otherwise) |
| `RetryPolicy` | `RetryPolicy` | (defaults) | Retry configuration for transient errors |
| `IsTokenExpired` | `bool` | (computed) | Whether the current access token has expired |

## API Reference - AuthService

Access via `client.Auth`.

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `SocialLogin` | `string provider, string token, CancellationToken ct = default` | `Task<TokenPairResponse>` | Login with Google/Apple |
| `GuestLogin` | `string deviceId, CancellationToken ct = default` | `Task<TokenPairResponse>` | Login with device ID |
| `RefreshToken` | `CancellationToken ct = default` | `Task<TokenPairResponse>` | Refresh access token |
| `Logout` | `CancellationToken ct = default` | `Task` | Invalidate session |

## API Reference - GameService

Access via `client.Game`.

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `GameInit` | `string gameId, string platform, ct` | `Task<GameInitResponse>` | Get maintenance, version, settings |
| `ListActiveBanners` | `string gameId, string platform = "", ct` | `Task<List<Banner>>` | List active banners |
| `RecordBannerClick` | `string gameId, string bannerId, ct` | `Task` | Record banner click |
| `ListActiveEvents` | `string gameId, ct` | `Task<List<Event>>` | List active events |
| `ParticipateEvent` | `string gameId, string eventId, ct` | `Task<EventParticipation>` | Participate in event |
| `ClaimEventReward` | `string gameId, string eventId, ct` | `Task<EventParticipation>` | Claim event reward |
| `RegisterPushToken` | `string gameId, string platform, string token, ct` | `Task<PushToken>` | Register push token |
| `UnregisterPushToken` | `string gameId, ct` | `Task` | Remove push token |
| `ListProducts` | `string gameId, ct` | `Task<List<Product>>` | List products |
| `VerifyReceipt` | `string gameId, string store, string productId, string transactionId, string receipt, ct` | `Task<Payment>` | Verify purchase receipt |
| `PaymentHistory` | `string gameId, ct` | `Task<List<Payment>>` | Get payment history |
| `TrackEvents` | `string gameId, List<TrackEvent> events, ct` | `Task` | Send analytics events |
| `ListMailbox` | `string gameId, ct` | `Task<List<MailMessage>>` | List mailbox messages |
| `ReadMail` | `string gameId, string mailId, ct` | `Task` | Mark mail as read |
| `ClaimMail` | `string gameId, string mailId, ct` | `Task<MailMessage>` | Claim mail attachments |
| `RedeemCoupon` | `string gameId, string code, ct` | `Task<RedeemCouponResponse>` | Redeem coupon code |
| `SubmitScore` | `string gameId, string leaderboardId, double score, ct` | `Task<SubmitScoreResponse>` | Submit leaderboard score |
| `GetRankings` | `string gameId, string leaderboardId, int limit = 100, int offset = 0, ct` | `Task<GetRankingsResponse>` | Get leaderboard rankings |
| `GetMyRank` | `string gameId, string leaderboardId, ct` | `Task<GetMyRankResponse>` | Get current user rank |
| `GetClientConfigs` | `string gameId, ct` | `Task<ClientConfigResponse>` | Get remote configuration |

All methods accept an optional `CancellationToken ct = default` as the last parameter.

## Error Handling

```csharp
try
{
    var banners = await client.Game.ListActiveBanners("invalid-id");
}
catch (GamePlatformException ex)
{
    Console.WriteLine($"ErrorCode:  {ex.ErrorCode}");
    Console.WriteLine($"Message:    {ex.Message}");
    Console.WriteLine($"GrpcCode:   {ex.GrpcCode}");
    Console.WriteLine($"Retryable:  {ex.IsRetryable}");
    Console.WriteLine($"AuthError:  {ex.IsAuthError}");
}
```

## Retry Behavior

| Property | Type | Default | Description |
|----------|------|---------|-------------|
| `MaxRetries` | `int` | 3 | Maximum retry attempts |
| `InitialBackoff` | `TimeSpan` | 200ms | Initial backoff duration |
| `MaxBackoff` | `TimeSpan` | 5s | Maximum backoff duration |
| `BackoffMultiplier` | `double` | 2.0 | Backoff multiplier per attempt |
| Jitter | - | 0-50ms | Random jitter added to each backoff |

Retryable gRPC status codes: `Unavailable`, `DeadlineExceeded`, `ResourceExhausted`.

## Auto Token Refresh

The `GamePlatformInterceptor` automatically:

1. Attaches the Bearer token to every outgoing gRPC call
2. On `Unauthenticated` (401) response, attempts to refresh the token automatically
3. If refresh fails, propagates the original error as `GamePlatformException`

## Platform Notes

### Android

Add cleartext traffic permission to `AndroidManifest.xml` for development:

```xml
<application android:usesCleartextTraffic="true" ...>
```

### iOS

Add an ATS (App Transport Security) exception in `Info.plist` for HTTP connections:

```xml
<key>NSAppTransportSecurity</key>
<dict>
    <key>NSAllowsArbitraryLoads</key>
    <true/>
</dict>
```

### WebGL

For WebGL builds, use `Grpc.Net.Client.Web.GrpcWebHandler` as the HTTP handler to route through gRPC-Web:

```csharp
var handler = new Grpc.Net.Client.Web.GrpcWebHandler(new HttpClientHandler());
var channel = GrpcChannel.ForAddress("http://your-server:51311", new GrpcChannelOptions
{
    HttpHandler = handler
});
```

### IL2CPP

When using IL2CPP scripting backend, add a `link.xml` file to preserve reflection types:

```xml
<linker>
    <assembly fullname="Google.Protobuf" preserve="all"/>
    <assembly fullname="Grpc.Core" preserve="all"/>
    <assembly fullname="Grpc.Net.Client" preserve="all"/>
</linker>
```
