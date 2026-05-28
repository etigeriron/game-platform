# Game Platform C++ SDK

C++ client SDK for the Game Platform gRPC API. Designed for Unreal Engine and native desktop applications with synchronous API, automatic token management, and configurable retry.

## Requirements

- C++17 or later
- CMake 3.20+
- gRPC C++ libraries
- Protobuf libraries

## Installation

### CMake (add as subdirectory)

```cmake
add_subdirectory(path/to/game-platform/sdk/cpp)
target_link_libraries(your_target PRIVATE gameplatform_sdk)
```

### Building from Source

```bash
cd sdk/cpp
mkdir build && cd build
cmake ..
make
```

### Installing Dependencies

**vcpkg:**

```bash
vcpkg install grpc protobuf
```

**apt (Debian/Ubuntu):**

```bash
sudo apt install -y libgrpc++-dev protobuf-compiler-grpc libprotobuf-dev
```

**brew (macOS):**

```bash
brew install grpc protobuf
```

## Quick Start

```cpp
#include "gameplatform_client.h"
#include "auth_service.h"
#include "game_service.h"
#include "gameplatform_error.h"
#include <iostream>

int main() {
    try {
        auto client = std::make_shared<gameplatform::GamePlatformClient>("localhost:51316", true);

        auto tokens = client->auth().guest_login("device-12345");
        std::cout << "Logged in! Expires in " << tokens.expires_in << "s" << std::endl;

        auto banners_resp = client->game().list_active_banners("your-game-id");
        std::cout << "Found " << banners_resp.banners_size() << " banners" << std::endl;

        client->auth().logout();
    } catch (const gameplatform::GamePlatformException& ex) {
        std::cerr << "Error [" << ex.error_code << "]: " << ex.what() << std::endl;
    }
    return 0;
}
```

## Constructor

```cpp
// GamePlatformClient(server_address, debug)
auto client = std::make_shared<gameplatform::GamePlatformClient>("localhost:51316", true);

// Configure retry options
client->retry_options.max_retries = 5;
client->retry_options.initial_backoff_ms = 300;
client->retry_options.max_backoff_ms = 10000;
client->retry_options.backoff_multiplier = 2.0;
```

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `server_address` | `const std::string&` | (required) | Server address, e.g. `"localhost:51316"` |
| `debug` | `bool` | `false` | Enable debug logging to `std::cout` |

## API Reference - AuthService

Access via `client->auth()`.

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `social_login` | `const std::string& provider, const std::string& token` | `TokenResult` | Login with Google/Apple |
| `guest_login` | `const std::string& device_id` | `TokenResult` | Login with device ID |
| `refresh_token` | (none) | `void` | Refresh access token |
| `logout` | (none) | `void` | Invalidate session |

`TokenResult` contains: `std::string access_token`, `std::string refresh_token`, `int64_t expires_in`.

## API Reference - GameService

Access via `client->game()`. All methods are synchronous (blocking).

| Method | Parameters | Return | Description |
|--------|-----------|--------|-------------|
| `game_init` | `game_id, platform` | `GameInitResponse` | Get maintenance, version, settings |
| `list_active_banners` | `game_id, platform = ""` | `ListBannersResponse` | List active banners |
| `record_banner_click` | `game_id, banner_id` | `void` | Record banner click |
| `list_active_events` | `game_id` | `ListEventsResponse` | List active events |
| `participate_event` | `game_id, event_id` | `ParticipateEventResponse` | Participate in event |
| `claim_event_reward` | `game_id, event_id` | `ClaimEventRewardResponse` | Claim event reward |
| `register_push_token` | `game_id, platform, token` | `PushToken` | Register push token |
| `unregister_push_token` | `game_id` | `void` | Remove push token |
| `list_products` | `game_id` | `ListProductsResponse` | List products |
| `verify_receipt` | `game_id, store, product_id, transaction_id, receipt` | `Payment` | Verify purchase receipt |
| `payment_history` | `game_id` | `ListPaymentsResponse` | Get payment history |
| `track_events` | `game_id, const std::vector<TrackEvent>& events` | `void` | Send analytics events |
| `list_mailbox` | `game_id` | `ListMailsResponse` | List mailbox messages |
| `read_mail` | `game_id, mail_id` | `void` | Mark mail as read |
| `claim_mail` | `game_id, mail_id` | `MailMessage` | Claim mail attachments |
| `redeem_coupon` | `game_id, code` | `RedeemCouponResponse` | Redeem coupon code |
| `submit_score` | `game_id, leaderboard_id, double score` | `SubmitScoreResponse` | Submit leaderboard score |
| `get_rankings` | `game_id, leaderboard_id, int limit = 100, int offset = 0` | `GetRankingsResponse` | Get leaderboard rankings |
| `get_my_rank` | `game_id, leaderboard_id` | `GetMyRankResponse` | Get current user rank |
| `get_client_configs` | `game_id` | `ClientConfigResponse` | Get remote configuration |

All return types are in the `gameplatform::game::v1` namespace (e.g., `gameplatform::game::v1::ListBannersResponse`).

## Error Handling

```cpp
try {
    auto banners = client->game().list_active_banners("invalid-id");
} catch (const gameplatform::GamePlatformException& ex) {
    std::cerr << "error_code:  " << ex.error_code << std::endl;
    std::cerr << "message:     " << ex.what() << std::endl;
    std::cerr << "grpc_code:   " << ex.grpc_code << std::endl;
    std::cerr << "retryable:   " << ex.is_retryable() << std::endl;
    std::cerr << "auth_error:  " << ex.is_auth_error() << std::endl;
}
```

`GamePlatformException` extends `std::runtime_error`. Use `ex.what()` for the error message.

## Retry Configuration

```cpp
struct RetryOptions {
    int max_retries = 3;          // Maximum retry attempts
    int initial_backoff_ms = 200; // Initial backoff in milliseconds
    int max_backoff_ms = 5000;    // Maximum backoff in milliseconds
    double backoff_multiplier = 2.0; // Backoff multiplier per attempt
};
```

Modify via `client->retry_options`:

```cpp
client->retry_options.max_retries = 5;
client->retry_options.initial_backoff_ms = 300;
```

Retryable gRPC status codes: `UNAVAILABLE`, `DEADLINE_EXCEEDED`, `RESOURCE_EXHAUSTED`.

The retry implementation uses a thread-local random number generator (`std::mt19937`) for jitter, which is safe for multi-threaded use.

## Unreal Engine Notes

### Synchronous Calls

All SDK methods are synchronous (blocking). In Unreal Engine, call them from a background thread to avoid blocking the game thread:

```cpp
AsyncTask(ENamedThreads::AnyBackgroundThreadNormalTask, [client]() {
    try {
        auto banners = client->game().list_active_banners("your-game-id");
        // Marshal result back to game thread
        AsyncTask(ENamedThreads::GameThread, [banners]() {
            // Update UI with banners
        });
    } catch (const gameplatform::GamePlatformException& ex) {
        UE_LOG(LogTemp, Error, TEXT("GamePlatformSDK: %s"), UTF8_TO_TCHAR(ex.what()));
    }
});
```

### Shared Pointer

`GamePlatformClient` inherits from `std::enable_shared_from_this<GamePlatformClient>`. Always create via `std::make_shared`:

```cpp
auto client = std::make_shared<gameplatform::GamePlatformClient>("localhost:51316");
```

### Build.cs Module Rules

To integrate in an Unreal module, add to your `.Build.cs`:

```csharp
PublicIncludePaths.Add("path/to/sdk/cpp/src");
PublicIncludePaths.Add("path/to/sdk/cpp/generated");
PublicAdditionalLibraries.Add("path/to/libgameplatform_sdk.a");
// Link gRPC and Protobuf libraries
```

### Credentials

The SDK uses `grpc::InsecureChannelCredentials()` by default. For production TLS:

```cpp
auto creds = grpc::SslCredentials(grpc::SslCredentialsOptions());
// Modify GamePlatformClient constructor or channel creation to use creds
```

### Interceptor

The `GamePlatformInterceptor` automatically attaches the Bearer token to every outgoing request via gRPC's experimental interceptor API (`PRE_SEND_INITIAL_METADATA` hook point).
