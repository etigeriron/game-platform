#pragma once
#include <string>
#include <memory>
#include <grpcpp/grpcpp.h>
#include "auth/v1/auth.grpc.pb.h"

namespace gameplatform {

class GamePlatformClient;

struct TokenResult {
    std::string access_token;
    std::string refresh_token;
    int64_t expires_in;
};

class AuthService {
public:
    AuthService(GamePlatformClient* client, std::shared_ptr<grpc::Channel> channel);

    /// Login with a social provider.
    TokenResult social_login(const std::string& provider, const std::string& token);

    /// Login as guest with device ID.
    TokenResult guest_login(const std::string& device_id);

    /// Refresh the access token.
    void refresh_token();

    /// Logout and invalidate tokens.
    void logout();

private:
    GamePlatformClient* client_;
    std::shared_ptr<grpc::Channel> channel_;
    std::unique_ptr<gameplatform::auth::v1::AuthService::Stub> stub_;
};

} // namespace gameplatform
