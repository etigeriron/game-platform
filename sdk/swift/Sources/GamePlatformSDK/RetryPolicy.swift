import Foundation
import GRPC

public struct RetryOptions {
    public var maxRetries: Int
    public var initialBackoffMs: Int
    public var maxBackoffMs: Int
    public var backoffMultiplier: Double

    public init(maxRetries: Int = 3, initialBackoffMs: Int = 200, maxBackoffMs: Int = 5000, backoffMultiplier: Double = 2.0) {
        self.maxRetries = maxRetries
        self.initialBackoffMs = initialBackoffMs
        self.maxBackoffMs = maxBackoffMs
        self.backoffMultiplier = backoffMultiplier
    }
}

func withRetry<T>(opts: RetryOptions, block: () async throws -> T) async throws -> T {
    var attempt = 0
    var backoff = opts.initialBackoffMs

    while true {
        do {
            return try await block()
        } catch let error as GRPCStatus {
            let retryable = [GRPCStatus.Code.unavailable, .deadlineExceeded, .resourceExhausted].contains(error.code)
            if retryable && attempt < opts.maxRetries {
                attempt += 1
                let jitter = Int.random(in: 0..<50)
                try await Task.sleep(nanoseconds: UInt64((backoff + jitter) * 1_000_000))
                backoff = min(Int(Double(backoff) * opts.backoffMultiplier), opts.maxBackoffMs)
            } else {
                throw GamePlatformError.from(error)
            }
        }
    }
}
