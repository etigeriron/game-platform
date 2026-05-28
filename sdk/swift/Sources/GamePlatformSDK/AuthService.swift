import Foundation
import GRPC

/// Token result from authentication operations.
public struct TokenResult {
    public let accessToken: String
    public let refreshToken: String
    public let expiresIn: Int64
}

/// Authentication service wrapper.
public final class AuthServiceWrapper {
    private weak var client: GamePlatformClient?
    private let stub: Auth_V1_AuthServiceNIOClient

    init(client: GamePlatformClient, channel: GRPCChannel) {
        self.client = client
        self.stub = Auth_V1_AuthServiceNIOClient(channel: channel)
    }

    /// Login with a social provider (Google, Apple).
    /// - Parameters:
    ///   - provider: Social provider name ("google", "apple")
    ///   - token: OAuth token from the provider
    /// - Returns: Token result with access and refresh tokens
    public func socialLogin(provider: String, token: String) async throws -> TokenResult {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("socialLogin provider=\(provider)")

        var request = Auth_V1_SocialLoginRequest()
        request.provider = provider
        request.token = token

        let resp = try await withRetry(opts: client.retryOptions) {
            try await self.stub.socialLogin(request, callOptions: client.callOptions()).response.get()
        }
        client.setTokens(access: resp.accessToken, refresh: resp.refreshToken, expiresIn: resp.expiresIn)
        return TokenResult(accessToken: resp.accessToken, refreshToken: resp.refreshToken, expiresIn: resp.expiresIn)
    }

    /// Login as guest with device ID.
    /// - Parameter deviceId: Unique device identifier
    /// - Returns: Token result with access and refresh tokens
    public func guestLogin(deviceId: String) async throws -> TokenResult {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("guestLogin deviceId=\(deviceId)")

        var request = Auth_V1_GuestLoginRequest()
        request.deviceID = deviceId

        let resp = try await withRetry(opts: client.retryOptions) {
            try await self.stub.guestLogin(request, callOptions: client.callOptions()).response.get()
        }
        client.setTokens(access: resp.accessToken, refresh: resp.refreshToken, expiresIn: resp.expiresIn)
        return TokenResult(accessToken: resp.accessToken, refreshToken: resp.refreshToken, expiresIn: resp.expiresIn)
    }

    /// Refresh the access token using the stored refresh token.
    public func refreshToken() async throws {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("refreshToken")
        guard let refreshTok = client.refreshTokenValue else {
            throw GamePlatformError(grpcCode: .failedPrecondition, errorCode: "NO_REFRESH_TOKEN", errorMessage: "No refresh token available")
        }

        var request = Auth_V1_RefreshTokenRequest()
        request.refreshToken = refreshTok

        let resp = try await self.stub.refreshToken(request, callOptions: client.callOptions()).response.get()
        client.setTokens(access: resp.accessToken, refresh: resp.refreshToken, expiresIn: resp.expiresIn)
    }

    /// Logout and invalidate current tokens.
    public func logout() async throws {
        guard let client = client else { throw GamePlatformError(grpcCode: .internalError, errorCode: "CLIENT_DISPOSED", errorMessage: "Client has been disposed") }
        client.log("logout")

        let request = Auth_V1_LogoutRequest()
        _ = try await self.stub.logout(request, callOptions: client.callOptions()).response.get()
        client.clearTokens()
    }
}
