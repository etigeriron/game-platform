import Foundation
import GRPC
import NIOCore
import NIOHPACK

/// Client interceptor factory that attaches Bearer token to requests.
public final class GamePlatformInterceptorFactory: ClientInterceptorFactoryProtocol {
    private weak var client: GamePlatformClient?

    init(client: GamePlatformClient) {
        self.client = client
    }

    public func makeInterceptors() -> [ClientInterceptor<Any, Any>] {
        // Note: grpc-swift uses typed interceptors per service.
        // This is a simplified representation. The actual implementation
        // should use the generated interceptor protocols for each service.
        return []
    }
}

// For grpc-swift, token attachment is done via CallOptions metadata:
extension GamePlatformClient {
    func callOptions() -> CallOptions {
        var options = CallOptions()
        if let token = accessToken {
            options.customMetadata.add(name: "authorization", value: "Bearer \(token)")
        }
        return options
    }
}
