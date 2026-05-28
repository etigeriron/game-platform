# Game Platform Kotlin SDK

Kotlin client SDK for the Game Platform gRPC API. Designed for Android and JVM applications with Kotlin coroutines, automatic token management, and configurable retry.

## Requirements

- JDK 17+
- Android API 26+ (for Android targets)
- Kotlin 2.1+
- Kotlin Coroutines 1.9+

## Installation

Add to your `build.gradle.kts`:

```kotlin
dependencies {
    implementation("com.gameplatform.sdk:game-platform-sdk:0.1.0")

    // Required transitive dependencies
    implementation("io.grpc:grpc-kotlin-stub:1.4.1")
    implementation("io.grpc:grpc-protobuf:1.68.0")
    implementation("io.grpc:grpc-okhttp:1.68.0")
    implementation("com.google.protobuf:protobuf-kotlin:4.29.0")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-core:1.9.0")
}
```

## Quick Start

```kotlin
import com.gameplatform.sdk.GamePlatformClient
import com.gameplatform.sdk.GamePlatformException
import kotlinx.coroutines.runBlocking

fun main() = runBlocking {
    val client = GamePlatformClient("localhost", 9090, debug = true)

    client.use {
        val tokens = it.auth.guestLogin("device-12345")
        println("Logged in! Expires in ${tokens.expiresIn}s")

        val banners = it.game.listActiveBanners("your-game-id")
        println("Found ${banners.size} banners")

        it.auth.logout()
    }
}
```

## Android ViewModel Integration

```kotlin
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.gameplatform.sdk.GamePlatformClient
import com.gameplatform.sdk.GamePlatformException
import com.gameplatform.sdk.RetryOptions
import kotlinx.coroutines.launch

class GameViewModel : ViewModel() {
    // Use 10.0.2.2 for Android emulator to reach host machine
    private val client = GamePlatformClient(
        serverHost = "10.0.2.2",
        serverPort = 9090,
        debug = true,
        retryOptions = RetryOptions(maxRetries = 5)
    )

    fun login(deviceId: String) {
        viewModelScope.launch {
            try {
                val tokens = client.auth.guestLogin(deviceId)
                // Update UI state with login result
            } catch (ex: GamePlatformException) {
                // Handle error
            }
        }
    }

    override fun onCleared() {
        super.onCleared()
        client.close()
    }
}
```

## Constructor Parameters

```kotlin
val client = GamePlatformClient(
    serverHost = "localhost",    // Server hostname
    serverPort = 9090,           // gRPC port (default: 9090)
    usePlaintext = true,         // No TLS (default: true)
    debug = false,               // Debug logging (default: false)
    retryOptions = RetryOptions( // Retry configuration
        maxRetries = 3,
        initialBackoffMs = 200,
        maxBackoffMs = 5000,
        backoffMultiplier = 2.0
    )
)
```

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `serverHost` | `String` | (required) | Server hostname |
| `serverPort` | `Int` | `9090` | gRPC port |
| `usePlaintext` | `Boolean` | `true` | Disable TLS for development |
| `debug` | `Boolean` | `false` | Enable debug logging to `println` |
| `retryOptions` | `RetryOptions` | (defaults) | Retry configuration |

## API Reference - AuthService

Access via `client.auth`. All methods are `suspend` functions.

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `socialLogin` | `provider: String, token: String` | `TokenResult` | Login with Google/Apple |
| `guestLogin` | `deviceId: String` | `TokenResult` | Login with device ID |
| `refreshToken` | (none) | `Unit` | Refresh access token |
| `logout` | (none) | `Unit` | Invalidate session |

`TokenResult` is a data class: `TokenResult(accessToken: String, refreshToken: String, expiresIn: Long)`.

## API Reference - GameService

Access via `client.game`. All methods are `suspend` functions.

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `gameInit` | `gameId, platform` | `GameInitResponse` | Get maintenance, version, settings |
| `listActiveBanners` | `gameId, platform = ""` | `List<Banner>` | List active banners |
| `recordBannerClick` | `gameId, bannerId` | `Unit` | Record banner click |
| `listActiveEvents` | `gameId` | `List<Event>` | List active events |
| `participateEvent` | `gameId, eventId` | `EventParticipation` | Participate in event |
| `claimEventReward` | `gameId, eventId` | `EventParticipation` | Claim event reward |
| `registerPushToken` | `gameId, platform, token` | `PushToken` | Register push token |
| `unregisterPushToken` | `gameId` | `Unit` | Remove push token |
| `listProducts` | `gameId` | `List<Product>` | List products |
| `verifyReceipt` | `gameId, store, productId, transactionId, receipt` | `Payment` | Verify purchase receipt |
| `paymentHistory` | `gameId` | `List<Payment>` | Get payment history |
| `trackEvents` | `gameId, events: List<TrackEvent>` | `Unit` | Send analytics events |
| `listMailbox` | `gameId` | `List<MailMessage>` | List mailbox messages |
| `readMail` | `gameId, mailId` | `Unit` | Mark mail as read |
| `claimMail` | `gameId, mailId` | `MailMessage` | Claim mail attachments |
| `redeemCoupon` | `gameId, code` | `RedeemCouponResponse` | Redeem coupon code |
| `submitScore` | `gameId, leaderboardId, score: Double` | `SubmitScoreResponse` | Submit leaderboard score |
| `getRankings` | `gameId, leaderboardId, limit = 100, offset = 0` | `GetRankingsResponse` | Get leaderboard rankings |
| `getMyRank` | `gameId, leaderboardId` | `GetMyRankResponse` | Get current user rank |
| `getClientConfigs` | `gameId` | `ClientConfigResponse` | Get remote configuration |

## Error Handling

```kotlin
try {
    val banners = client.game.listActiveBanners("invalid-id")
} catch (ex: GamePlatformException) {
    println("errorCode: ${ex.errorCode}")
    println("message:   ${ex.message}")
    println("grpcCode:  ${ex.grpcCode}")
    println("retryable: ${ex.isRetryable}")
    println("authError: ${ex.isAuthError}")
}
```

## Retry Configuration

```kotlin
data class RetryOptions(
    val maxRetries: Int = 3,
    val initialBackoffMs: Long = 200,
    val maxBackoffMs: Long = 5000,
    val backoffMultiplier: Double = 2.0
)
```

Retryable gRPC status codes: `UNAVAILABLE`, `DEADLINE_EXCEEDED`, `RESOURCE_EXHAUSTED`.

## Android Notes

### Emulator Networking

Use `10.0.2.2` as the server host when running on the Android emulator to reach the host machine's `localhost`.

### Transport

The SDK uses `grpc-okhttp` instead of `grpc-netty`, which is Android-friendly and avoids Netty dependency conflicts common in Android builds.

### Cleartext Traffic

For development with plaintext gRPC, add to `AndroidManifest.xml`:

```xml
<application android:usesCleartextTraffic="true" ...>
```

### Resource Cleanup

`GamePlatformClient` implements `AutoCloseable`. Use `.use {}` block or call `.close()` explicitly to release the gRPC channel:

```kotlin
client.use { c ->
    // Use client
} // Automatically closed here
```

### Token State

- `client.isTokenExpired` - Whether the access token has expired
- Token is automatically attached to all gRPC calls via `GamePlatformInterceptor`
