#pragma once
#include <functional>
#include <thread>
#include <random>
#include <algorithm>
#include <grpcpp/grpcpp.h>
#include "gameplatform_client.h"
#include "gameplatform_error.h"

namespace gameplatform {

inline bool is_retryable_code(grpc::StatusCode code) {
    return code == grpc::StatusCode::UNAVAILABLE ||
           code == grpc::StatusCode::DEADLINE_EXCEEDED ||
           code == grpc::StatusCode::RESOURCE_EXHAUSTED;
}

/// Execute a gRPC call with retry logic for transient errors.
/// The caller provides a lambda that performs the gRPC call and returns
/// the grpc::Status. On success, the result is available via the
/// captured response parameter.
template<typename Fn>
grpc::Status with_retry(const RetryOptions& opts, Fn&& fn) {
    int attempt = 0;
    int backoff_ms = opts.initial_backoff_ms;
    static thread_local std::mt19937 rng(std::random_device{}());

    while (true) {
        grpc::Status status = fn();
        if (status.ok()) {
            return status;
        }

        if (!is_retryable_code(status.error_code()) || attempt >= opts.max_retries) {
            return status;
        }

        attempt++;
        std::uniform_int_distribution<int> dist(0, 49);
        int jitter = dist(rng);
        std::this_thread::sleep_for(std::chrono::milliseconds(backoff_ms + jitter));
        backoff_ms = std::min(
            static_cast<int>(backoff_ms * opts.backoff_multiplier),
            opts.max_backoff_ms);
    }
}

} // namespace gameplatform
