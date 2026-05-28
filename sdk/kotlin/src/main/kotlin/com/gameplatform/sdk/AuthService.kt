package com.gameplatform.sdk

import auth.v1.AuthServiceGrpcKt
import auth.v1.guestLoginRequest
import auth.v1.socialLoginRequest
import auth.v1.refreshTokenRequest
import auth.v1.logoutRequest
import io.grpc.Channel

class AuthService internal constructor(
    private val client: GamePlatformClient,
    channel: Channel
) {
    private val stub = AuthServiceGrpcKt.AuthServiceCoroutineStub(channel)

    suspend fun socialLogin(provider: String, token: String): TokenResult {
        client.log("socialLogin provider=$provider")
        val resp = withRetry(client.retryOptions) {
            stub.socialLogin(socialLoginRequest {
                this.provider = provider
                this.token = token
            })
        }
        client.setTokens(resp.accessToken, resp.refreshToken, resp.expiresIn)
        return TokenResult(resp.accessToken, resp.refreshToken, resp.expiresIn)
    }

    suspend fun guestLogin(deviceId: String): TokenResult {
        client.log("guestLogin deviceId=$deviceId")
        val resp = withRetry(client.retryOptions) {
            stub.guestLogin(guestLoginRequest { this.deviceId = deviceId })
        }
        client.setTokens(resp.accessToken, resp.refreshToken, resp.expiresIn)
        return TokenResult(resp.accessToken, resp.refreshToken, resp.expiresIn)
    }

    suspend fun refreshToken() {
        client.log("refreshToken")
        val token = client.refreshTokenValue ?: throw GamePlatformException(
            io.grpc.Status.Code.FAILED_PRECONDITION, "NO_REFRESH_TOKEN", "No refresh token"
        )
        val resp = stub.refreshToken(refreshTokenRequest { this.refreshToken = token })
        client.setTokens(resp.accessToken, resp.refreshToken, resp.expiresIn)
    }

    suspend fun logout() {
        client.log("logout")
        stub.logout(logoutRequest {})
        client.clearTokens()
    }
}

data class TokenResult(val accessToken: String, val refreshToken: String, val expiresIn: Long)
