package com.gameplatform.sdk

import io.grpc.*

/**
 * Client interceptor that attaches Bearer token to metadata.
 */
internal class GamePlatformInterceptor(
    private val client: GamePlatformClient
) : ClientInterceptor {

    override fun <ReqT, RespT> interceptCall(
        method: MethodDescriptor<ReqT, RespT>,
        callOptions: CallOptions,
        next: Channel
    ): ClientCall<ReqT, RespT> {
        return object : ForwardingClientCall.SimpleForwardingClientCall<ReqT, RespT>(
            next.newCall(method, callOptions)
        ) {
            override fun start(responseListener: Listener<RespT>, headers: Metadata) {
                client.accessToken?.let { token ->
                    headers.put(
                        Metadata.Key.of("authorization", Metadata.ASCII_STRING_MARSHALLER),
                        "Bearer $token"
                    )
                }
                super.start(responseListener, headers)
            }
        }
    }
}
