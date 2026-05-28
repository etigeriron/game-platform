import Foundation
import GRPC
import NIOPosix

/// Main entry point for the Game Platform Swift SDK.
/// Create once and reuse. Thread-safe.
public final class GamePlatformClient {
    private let group: MultiThreadedEventLoopGroup
    private let channel: GRPCChannel

    public internal(set) var accessToken: String?
    public internal(set) var refreshTokenValue: String?
    public internal(set) var tokenExpiresAt: Date?
    public var debug: Bool
    public var retryOptions: RetryOptions

    public lazy var auth: AuthServiceWrapper = AuthServiceWrapper(client: self, channel: channel)
    public lazy var game: GameServiceWrapper = GameServiceWrapper(client: self, channel: channel)

    public var isTokenExpired: Bool {
        guard let expiresAt = tokenExpiresAt else { return false }
        return Date() >= expiresAt
    }

    /// Initialize the GamePlatformClient.
    /// - Parameters:
    ///   - host: Server hostname (e.g., "localhost")
    ///   - port: Server gRPC port (default 9090)
    ///   - useTLS: Use TLS. Default false for development.
    ///   - debug: Enable debug logging.
    public init(host: String, port: Int = 9090, useTLS: Bool = false, debug: Bool = false, retryOptions: RetryOptions = RetryOptions()) {
        self.debug = debug
        self.retryOptions = retryOptions
        self.group = MultiThreadedEventLoopGroup(numberOfThreads: 1)

        if useTLS {
            self.channel = ClientConnection.usingTLSBackedByNIOSSL(on: group)
                .connect(host: host, port: port)
        } else {
            self.channel = ClientConnection.insecure(group: group)
                .connect(host: host, port: port)
        }
    }

    internal func log(_ message: String) {
        if debug { print("[GamePlatformSDK] \(message)") }
    }

    internal func setTokens(access: String, refresh: String, expiresIn: Int64) {
        accessToken = access
        refreshTokenValue = refresh
        tokenExpiresAt = Date().addingTimeInterval(TimeInterval(expiresIn))
    }

    internal func clearTokens() {
        accessToken = nil
        refreshTokenValue = nil
        tokenExpiresAt = nil
    }

    deinit {
        try? channel.close().wait()
        try? group.syncShutdownGracefully()
    }
}
