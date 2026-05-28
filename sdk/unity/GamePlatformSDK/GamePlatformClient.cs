using System;
using System.Threading.Tasks;
using Grpc.Core;
using Grpc.Core.Interceptors;
using Grpc.Net.Client;

namespace GamePlatform.SDK
{
    /// <summary>
    /// Main entry point for the Game Platform SDK (Unity / C#).
    /// Thread-safe. Create once and reuse.
    /// </summary>
    public class GamePlatformClient : IDisposable
    {
        private readonly GrpcChannel _channel;
        private readonly CallInvoker _invoker;

        /// <summary>Current access token. Set after login.</summary>
        public string AccessToken { get; internal set; }

        /// <summary>Current refresh token. Set after login.</summary>
        public string RefreshTokenValue { get; internal set; }

        /// <summary>Token expiry timestamp (UTC).</summary>
        public DateTime? TokenExpiresAt { get; internal set; }

        /// <summary>Auth service (login, refresh, logout).</summary>
        public AuthService Auth { get; }

        /// <summary>Game service (banners, events, payments, etc.).</summary>
        public GameService Game { get; }

        /// <summary>Enable debug logging to console.</summary>
        public bool DebugLogging { get; set; }

        /// <summary>Retry policy for transient errors.</summary>
        public RetryPolicy RetryPolicy { get; set; } = new RetryPolicy();

        /// <summary>
        /// Create a new GamePlatformClient.
        /// </summary>
        /// <param name="serverUrl">gRPC server URL, e.g. "http://localhost:51316"</param>
        public GamePlatformClient(string serverUrl)
        {
            _channel = GrpcChannel.ForAddress(serverUrl, new GrpcChannelOptions
            {
                // For Unity WebGL, use Grpc.Net.Client.Web
                MaxRetryAttempts = 0, // We handle retries in RetryPolicy
            });

            var interceptor = new GamePlatformInterceptor(this);
            _invoker = _channel.Intercept(interceptor);

            Auth = new AuthService(this, _invoker);
            Game = new GameService(this, _invoker);
        }

        /// <summary>Check if the current token is expired.</summary>
        public bool IsTokenExpired =>
            TokenExpiresAt.HasValue && DateTime.UtcNow >= TokenExpiresAt.Value;

        internal void Log(string message)
        {
            if (DebugLogging)
            {
                #if UNITY_ENGINE
                UnityEngine.Debug.Log($"[GamePlatformSDK] {message}");
                #else
                Console.WriteLine($"[GamePlatformSDK] {message}");
                #endif
            }
        }

        public void Dispose()
        {
            _channel?.Dispose();
        }
    }
}
