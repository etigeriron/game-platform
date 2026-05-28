package com.gameplatform.sdk

import io.grpc.Status
import io.grpc.StatusRuntimeException

/**
 * Game platform exception wrapping gRPC status codes.
 */
class GamePlatformException(
    val grpcCode: Status.Code,
    val errorCode: String,
    override val message: String
) : Exception(message) {

    val isRetryable: Boolean
        get() = grpcCode == Status.Code.UNAVAILABLE ||
                grpcCode == Status.Code.DEADLINE_EXCEEDED ||
                grpcCode == Status.Code.RESOURCE_EXHAUSTED

    val isAuthError: Boolean
        get() = grpcCode == Status.Code.UNAUTHENTICATED

    companion object {
        fun fromStatusException(ex: StatusRuntimeException): GamePlatformException {
            var msg = ex.status.description ?: ex.message ?: "Unknown error"
            var code = ""
            if (msg.startsWith("[")) {
                val endBracket = msg.indexOf(']')
                if (endBracket > 0) {
                    code = msg.substring(1, endBracket)
                    msg = msg.substring(endBracket + 2)
                }
            }
            return GamePlatformException(ex.status.code, code, msg)
        }
    }
}
