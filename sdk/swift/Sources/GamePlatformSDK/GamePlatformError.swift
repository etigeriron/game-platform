import Foundation
import GRPC

/// Game platform error wrapping gRPC status codes.
public struct GamePlatformError: Error, CustomStringConvertible {
    public let grpcCode: GRPCStatus.Code
    public let errorCode: String
    public let errorMessage: String

    public var isRetryable: Bool {
        grpcCode == .unavailable || grpcCode == .deadlineExceeded || grpcCode == .resourceExhausted
    }

    public var isAuthError: Bool {
        grpcCode == .unauthenticated
    }

    public var description: String {
        "GamePlatformError[\(errorCode)]: \(errorMessage) (grpc=\(grpcCode))"
    }

    static func from(_ status: GRPCStatus) -> GamePlatformError {
        var msg = status.message ?? "Unknown error"
        var code = ""
        if msg.hasPrefix("["), let endBracket = msg.firstIndex(of: "]") {
            code = String(msg[msg.index(after: msg.startIndex)..<endBracket])
            let afterBracket = msg.index(endBracket, offsetBy: 2, limitedBy: msg.endIndex) ?? msg.endIndex
            msg = String(msg[afterBracket...])
        }
        return GamePlatformError(grpcCode: status.code, errorCode: code, errorMessage: msg)
    }
}
