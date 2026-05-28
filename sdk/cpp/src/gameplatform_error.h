#pragma once
#include <stdexcept>
#include <string>
#include <grpcpp/grpcpp.h>

namespace gameplatform {

class GamePlatformException : public std::runtime_error {
public:
    grpc::StatusCode grpc_code;
    std::string error_code;

    GamePlatformException(grpc::StatusCode code, const std::string& err_code, const std::string& message)
        : std::runtime_error(message), grpc_code(code), error_code(err_code) {}

    bool is_retryable() const {
        return grpc_code == grpc::StatusCode::UNAVAILABLE ||
               grpc_code == grpc::StatusCode::DEADLINE_EXCEEDED ||
               grpc_code == grpc::StatusCode::RESOURCE_EXHAUSTED;
    }

    bool is_auth_error() const {
        return grpc_code == grpc::StatusCode::UNAUTHENTICATED;
    }

    static GamePlatformException from_status(const grpc::Status& status) {
        std::string msg = status.error_message();
        std::string code;
        if (!msg.empty() && msg[0] == '[') {
            auto end = msg.find(']');
            if (end != std::string::npos) {
                code = msg.substr(1, end - 1);
                msg = msg.substr(end + 2);
            }
        }
        return GamePlatformException(status.error_code(), code, msg);
    }
};

} // namespace gameplatform
