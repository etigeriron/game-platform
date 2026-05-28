using System;
using System.Threading;
using System.Threading.Tasks;
using Grpc.Core;
using GamePlatform.Proto.Auth.V1;

namespace GamePlatform.SDK
{
    /// <summary>
    /// Authentication service wrapper.
    /// </summary>
    public class AuthService
    {
        private readonly GamePlatformClient _client;
        private readonly GamePlatform.Proto.Auth.V1.AuthService.AuthServiceClient _grpcClient;

        internal AuthService(GamePlatformClient client, CallInvoker invoker)
        {
            _client = client;
            _grpcClient = new GamePlatform.Proto.Auth.V1.AuthService.AuthServiceClient(invoker);
        }

        /// <summary>Login with a social provider (Google, Apple).</summary>
        public async Task<TokenPairResponse> SocialLogin(
            string provider, string token, CancellationToken ct = default)
        {
            _client.Log($"SocialLogin provider={provider}");
            var resp = await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.SocialLoginAsync(
                    new SocialLoginRequest { Provider = provider, Token = token },
                    cancellationToken: ct).ResponseAsync);

            StoreTokens(resp);
            return resp;
        }

        /// <summary>Login as guest with device ID.</summary>
        public async Task<TokenPairResponse> GuestLogin(
            string deviceId, CancellationToken ct = default)
        {
            _client.Log($"GuestLogin deviceId={deviceId}");
            var resp = await _client.RetryPolicy.ExecuteAsync(() =>
                _grpcClient.GuestLoginAsync(
                    new GuestLoginRequest { DeviceId = deviceId },
                    cancellationToken: ct).ResponseAsync);

            StoreTokens(resp);
            return resp;
        }

        /// <summary>Refresh the access token using the stored refresh token.</summary>
        public async Task<TokenPairResponse> RefreshToken(CancellationToken ct = default)
        {
            _client.Log("RefreshToken");
            var resp = await _grpcClient.RefreshTokenAsync(
                new RefreshTokenRequest { RefreshToken = _client.RefreshTokenValue },
                cancellationToken: ct).ResponseAsync;

            StoreTokens(resp);
            return resp;
        }

        /// <summary>Logout and invalidate current tokens.</summary>
        public async Task Logout(CancellationToken ct = default)
        {
            _client.Log("Logout");
            await _grpcClient.LogoutAsync(new LogoutRequest(), cancellationToken: ct)
                .ResponseAsync;
            _client.AccessToken = null;
            _client.RefreshTokenValue = null;
            _client.TokenExpiresAt = null;
        }

        private void StoreTokens(TokenPairResponse resp)
        {
            _client.AccessToken = resp.AccessToken;
            _client.RefreshTokenValue = resp.RefreshToken;
            _client.TokenExpiresAt = DateTime.UtcNow.AddSeconds(resp.ExpiresIn);
        }
    }
}
