package com.gameplatform.sdk

import io.grpc.ManagedChannel
import io.grpc.ManagedChannelBuilder
import java.time.Instant
import java.util.concurrent.TimeUnit

/**
 * Main entry point for the Game Platform Kotlin SDK.
 * Thread-safe. Create once and reuse.
 *
 * @param serverHost Server hostname (e.g., "10.0.2.2" for Android emulator)
 * @param serverPort Server gRPC port (default 9090)
 * @param usePlaintext Use plaintext (no TLS). Default true for development.
 */
class GamePlatformClient(
    serverHost: String,
    serverPort: Int = 9090,
    usePlaintext: Boolean = true,
    var debug: Boolean = false,
    var retryOptions: RetryOptions = RetryOptions()
) : AutoCloseable {

    private val channel: ManagedChannel
    internal var accessToken: String? = null
    internal var refreshTokenValue: String? = null
    internal var tokenExpiresAt: Instant? = null

    val auth: AuthService
    val game: GameService

    val isTokenExpired: Boolean
        get() = tokenExpiresAt?.let { Instant.now() >= it } ?: false

    init {
        val builder = ManagedChannelBuilder
            .forAddress(serverHost, serverPort)
            .intercept(GamePlatformInterceptor(this))

        if (usePlaintext) builder.usePlaintext()

        channel = builder.build()
        auth = AuthService(this, channel)
        game = GameService(this, channel)
    }

    internal fun log(message: String) {
        if (debug) println("[GamePlatformSDK] $message")
    }

    internal fun setTokens(access: String, refresh: String, expiresIn: Long) {
        accessToken = access
        refreshTokenValue = refresh
        tokenExpiresAt = Instant.now().plusSeconds(expiresIn)
    }

    internal fun clearTokens() {
        accessToken = null
        refreshTokenValue = null
        tokenExpiresAt = null
    }

    override fun close() {
        channel.shutdown().awaitTermination(5, TimeUnit.SECONDS)
    }
}
