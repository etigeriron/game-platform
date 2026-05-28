#include "gameplatform_client.h"
#include "auth_service.h"
#include "game_service.h"
#include "gameplatform_interceptor.h"
#include <iostream>

namespace gameplatform {

GamePlatformClient::GamePlatformClient(const std::string& server_address, bool debug)
    : debug(debug) {
    grpc::ChannelArguments args;

    // Create channel with interceptor
    std::vector<std::unique_ptr<grpc::experimental::ClientInterceptorFactoryInterface>> factories;
    factories.push_back(std::make_unique<GamePlatformInterceptorFactory>(this));

    channel_ = grpc::experimental::CreateCustomChannelWithInterceptors(
        server_address,
        grpc::InsecureChannelCredentials(),
        args,
        std::move(factories));

    auth_ = std::make_shared<AuthService>(this, channel_);
    game_ = std::make_shared<GameService>(this, channel_);
}

GamePlatformClient::~GamePlatformClient() = default;

AuthService& GamePlatformClient::auth() { return *auth_; }
GameService& GamePlatformClient::game() { return *game_; }

bool GamePlatformClient::is_token_expired() const {
    if (token_expires_at_ == std::chrono::system_clock::time_point{}) {
        return false;
    }
    return std::chrono::system_clock::now() >= token_expires_at_;
}

void GamePlatformClient::set_tokens(const std::string& access, const std::string& refresh, int64_t expires_in) {
    access_token_ = access;
    refresh_token_ = refresh;
    token_expires_at_ = std::chrono::system_clock::now() + std::chrono::seconds(expires_in);
}

void GamePlatformClient::clear_tokens() {
    access_token_.clear();
    refresh_token_.clear();
    token_expires_at_ = {};
}

void GamePlatformClient::log(const std::string& message) const {
    if (debug) {
        std::cout << "[GamePlatformSDK] " << message << std::endl;
    }
}

} // namespace gameplatform
