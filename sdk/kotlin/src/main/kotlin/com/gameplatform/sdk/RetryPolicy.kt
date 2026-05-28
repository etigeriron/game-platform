package com.gameplatform.sdk

import io.grpc.Status
import io.grpc.StatusRuntimeException
import kotlinx.coroutines.delay
import kotlin.math.min
import kotlin.random.Random

data class RetryOptions(
    val maxRetries: Int = 3,
    val initialBackoffMs: Long = 200,
    val maxBackoffMs: Long = 5000,
    val backoffMultiplier: Double = 2.0
)

internal suspend fun <T> withRetry(
    opts: RetryOptions,
    block: suspend () -> T
): T {
    var attempt = 0
    var backoff = opts.initialBackoffMs

    while (true) {
        try {
            return block()
        } catch (ex: StatusRuntimeException) {
            val retryable = ex.status.code in listOf(
                Status.Code.UNAVAILABLE,
                Status.Code.DEADLINE_EXCEEDED,
                Status.Code.RESOURCE_EXHAUSTED
            )
            if (retryable && attempt < opts.maxRetries) {
                attempt++
                val jitter = Random.nextLong(0, 50)
                delay(backoff + jitter)
                backoff = min((backoff * opts.backoffMultiplier).toLong(), opts.maxBackoffMs)
            } else {
                throw GamePlatformException.fromStatusException(ex)
            }
        }
    }
}
