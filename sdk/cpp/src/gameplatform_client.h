#pragma once
#include <memory>
#include <string>
#include <chrono>
#include <grpcpp/grpcpp.h>

namespace gameplatform {

class AuthService;
class GameService;

struct RetryOptions {
    int max_retries = 3;
    int initial_backoff_ms = 200;
    int max_backoff_ms = 5000;
    double backoff_multiplier = 2.0;
};

class GamePlatformClient : public std::enable_shared_from_this<GamePlatformClient> {
public:
    explicit GamePlatformClient(const std::string& server_address, bool debug = false);
    ~GamePlatformClient();

    // Services
    AuthService& auth();
    GameService& game();

    // Token management (internal use)
    std::string access_token() const { return access_token_; }
    std::string refresh_token_value() const { return refresh_token_; }
    bool is_token_expired() const;

    void set_tokens(const std::string& access, const std::string& refresh, int64_t expires_in);
    void clear_tokens();

    void log(const std::string& message) const;

    bool debug = false;
    RetryOptions retry_options;

private:
    friend class AuthService;
    friend class GameService;

    std::shared_ptr<grpc::Channel> channel_;
    std::shared_ptr<AuthService> auth_;
    std::shared_ptr<GameService> game_;

    std::string access_token_;
    std::string refresh_token_;
    std::chrono::system_clock::time_point token_expires_at_;
};

} // namespace gameplatform
