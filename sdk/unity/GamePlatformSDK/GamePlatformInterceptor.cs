using System;
using System.Threading;
using System.Threading.Tasks;
using Grpc.Core;
using Grpc.Core.Interceptors;

namespace GamePlatform.SDK
{
    /// <summary>
    /// Interceptor that attaches Bearer token to every outgoing request
    /// and handles automatic token refresh on 401.
    /// </summary>
    internal class GamePlatformInterceptor : Interceptor
    {
        private readonly GamePlatformClient _client;

        internal GamePlatformInterceptor(GamePlatformClient client)
        {
            _client = client;
        }

        public override AsyncUnaryCall<TResponse> AsyncUnaryCall<TRequest, TResponse>(
            TRequest request,
            ClientInterceptorContext<TRequest, TResponse> context,
            AsyncUnaryCallContinuation<TRequest, TResponse> continuation)
        {
            var headers = context.Options.Headers ?? new Metadata();

            if (!string.IsNullOrEmpty(_client.AccessToken))
            {
                headers.Add("authorization", $"Bearer {_client.AccessToken}");
            }

            var newOptions = context.Options.WithHeaders(headers);
            var newContext = new ClientInterceptorContext<TRequest, TResponse>(
                context.Method, context.Host, newOptions);

            var call = continuation(request, newContext);

            return new AsyncUnaryCall<TResponse>(
                HandleResponse(call.ResponseAsync),
                call.ResponseHeadersAsync,
                call.GetStatus,
                call.GetTrailers,
                call.Dispose);
        }

        private async Task<TResponse> HandleResponse<TResponse>(Task<TResponse> responseTask)
        {
            try
            {
                return await responseTask;
            }
            catch (RpcException ex) when (ex.StatusCode == StatusCode.Unauthenticated)
            {
                // Attempt token refresh
                if (!string.IsNullOrEmpty(_client.RefreshTokenValue))
                {
                    try
                    {
                        await _client.Auth.RefreshToken();
                        // Caller should retry after refresh
                    }
                    catch
                    {
                        // Refresh failed, propagate original error
                    }
                }
                throw GamePlatformException.FromRpcException(ex);
            }
            catch (RpcException ex)
            {
                throw GamePlatformException.FromRpcException(ex);
            }
        }
    }
}
