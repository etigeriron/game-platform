# Game Platform Client SDKs

Official client SDKs for the Game Platform gRPC API. All SDKs provide:

- Type-safe gRPC communication
- Automatic authentication token management
- Configurable retry with exponential backoff
- Structured error handling with gRPC status codes
- Debug logging

## Available SDKs

| SDK | Language | Platform | Package Manager | Min Version | Transport |
|-----|----------|----------|-----------------|-------------|-----------|
| [Go](./go/) | Go | Server / CLI | `go get` | Go 1.25+ | grpc-go |
| [TypeScript](./typescript/) | TypeScript | Node.js / Browser | npm | Node 18+ | @protobuf-ts (gRPC + gRPC-Web) |
| [Unity](./unity/) | C# | Unity (iOS/Android/WebGL) | Unity Package | Unity 2021.3+ / .NET Standard 2.1 | Grpc.Net.Client |
| [Kotlin](./kotlin/) | Kotlin | Android / JVM | Gradle | JDK 17+ / Android API 26+ | grpc-kotlin + grpc-okhttp |
| [Swift](./swift/) | Swift | iOS / macOS | Swift Package Manager | iOS 13+ / macOS 12+ / Swift 5.9+ | grpc-swift (NIO) |
| [C++](./cpp/) | C++ | Unreal Engine / Desktop | CMake | C++17 | grpc++ |

## Architecture

All SDKs follow the same structure:

```
GamePlatformClient (connection + options)
  |-- Auth (login, refresh, logout)
  |-- Game (banners, events, push, payments, analytics, mail, coupon, leaderboard, config)
```

## Server Connection

| Protocol | Default Port | Use Case |
|----------|-------------|----------|
| gRPC (native) | 9090 | Mobile apps, server-to-server, desktop |
| gRPC-Gateway (REST) | 8080 | Browser fallback, simple HTTP clients |
| gRPC-Web | 8080 `/grpc/*` | Browser via gRPC-Web (TypeScript SDK) |

## API Categories

### AuthService (auth.proto)

- `SocialLogin` - Login with Google/Apple OAuth token
- `GuestLogin` - Login with device ID
- `RefreshToken` - Refresh expired access token
- `Logout` - Invalidate current session

### GameService (game.proto)

- **Game Init**: `GameInit` - Get maintenance, version, settings
- **Banners**: `ListActiveBanners`, `RecordBannerClick`
- **Events**: `ListActiveEvents`, `ParticipateEvent`, `ClaimEventReward`
- **Push**: `RegisterPushToken`, `UnregisterPushToken`
- **Products/Payments**: `ListProducts`, `VerifyReceipt`, `PaymentHistory`
- **Analytics**: `TrackEvents` - Send analytics events
- **Mail**: `ListMailbox`, `ReadMail`, `ClaimMail`
- **Coupon**: `RedeemCoupon`
- **Leaderboard**: `SubmitScore`, `GetRankings`, `GetMyRank`
- **Remote Config**: `GetClientConfigs`

## Proto Files

Proto definitions are located at:

```
proto/
  auth/v1/auth.proto      # Authentication service
  game/v1/game.proto       # Game service (client-facing)
  admin/v1/admin.proto     # Admin service (server-to-server)
```

### Regenerating SDK Code

```bash
# Generate Go server code
make proto

# Generate all SDK stubs
make sdk-all

# Generate individual SDK
make sdk-go
make sdk-ts
make sdk-unity
make sdk-cpp
make sdk-kotlin
make sdk-swift

# Clean generated code
make sdk-clean
```

## Authentication Flow

All SDKs follow the same authentication pattern:

1. Call `auth.socialLogin()` or `auth.guestLogin()` to obtain tokens
2. Tokens are automatically stored inside the client
3. All subsequent API calls include the Bearer token via interceptor
4. When the access token expires, call `auth.refreshToken()`
5. Call `auth.logout()` to invalidate the session

## Error Handling

All SDKs wrap gRPC errors into a platform-native error type:

| SDK | Error Type | Key Properties |
|-----|-----------|---------------|
| Go | `*GamePlatformError` | `GRPCCode`, `ErrorCode`, `Message`, `IsRetryable()`, `IsAuthError()` |
| TypeScript | `GamePlatformError` | `grpcCode`, `errorCode`, `message`, `isRetryable`, `isAuthError` |
| Unity (C#) | `GamePlatformException` | `GrpcCode`, `ErrorCode`, `Message`, `IsRetryable`, `IsAuthError` |
| Kotlin | `GamePlatformException` | `grpcCode`, `errorCode`, `message`, `isRetryable`, `isAuthError` |
| Swift | `GamePlatformError` | `grpcCode`, `errorCode`, `errorMessage`, `isRetryable`, `isAuthError` |
| C++ | `GamePlatformException` | `grpc_code`, `error_code`, `what()`, `is_retryable()`, `is_auth_error()` |

Error codes from the server follow the format `[CODE] message`, e.g., `[NOT_FOUND] Resource not found`.

## Contributing a New SDK

1. Create `sdk/<language>/` directory
2. Add `buf.gen.yaml` for proto code generation
3. Add `make sdk-<language>` target to Makefile
4. Implement the wrapper classes following the architecture above:
   - Client class with connection, token management, debug logging
   - Auth wrapper with login/refresh/logout + auto-token-storage
   - Game wrapper with all GameService RPCs + retry
   - Error type wrapping gRPC status codes
   - Retry utility with exponential backoff + jitter
   - Interceptor for automatic Bearer token attachment
5. Add `example/` directory with runnable example
6. Add `README.md` with Quick Start, API Reference, and platform-specific notes
