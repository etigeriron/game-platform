#include "auth_service.h"
#include "gameplatform_client.h"
#include "gameplatform_error.h"
#include "retry.h"

namespace gameplatform {

AuthService::AuthService(GamePlatformClient* client, std::shared_ptr<grpc::Channel> channel)
    : client_(client), channel_(std::move(channel)) {
    stub_ = gameplatform::auth::v1::AuthService::NewStub(channel_);
}

TokenResult AuthService::social_login(const std::string& provider, const std::string& token) {
    client_->log("social_login provider=" + provider);

    gameplatform::auth::v1::SocialLoginRequest req;
    req.set_provider(provider);
    req.set_token(token);
    gameplatform::auth::v1::TokenPairResponse resp;

    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->SocialLogin(&ctx, req, &resp);
    });

    if (!status.ok()) throw GamePlatformException::from_status(status);

    client_->set_tokens(resp.access_token(), resp.refresh_token(), resp.expires_in());
    return {resp.access_token(), resp.refresh_token(), resp.expires_in()};
}

TokenResult AuthService::guest_login(const std::string& device_id) {
    client_->log("guest_login device_id=" + device_id);

    gameplatform::auth::v1::GuestLoginRequest req;
    req.set_device_id(device_id);
    gameplatform::auth::v1::TokenPairResponse resp;

    auto status = with_retry(client_->retry_options, [&]() {
        grpc::ClientContext ctx;
        return stub_->GuestLogin(&ctx, req, &resp);
    });

    if (!status.ok()) throw GamePlatformException::from_status(status);

    client_->set_tokens(resp.access_token(), resp.refresh_token(), resp.expires_in());
    return {resp.access_token(), resp.refresh_token(), resp.expires_in()};
}

void AuthService::refresh_token() {
    client_->log("refresh_token");

    if (client_->refresh_token_value().empty()) {
        throw GamePlatformException(grpc::StatusCode::FAILED_PRECONDITION,
            "NO_REFRESH_TOKEN", "No refresh token available");
    }

    gameplatform::auth::v1::RefreshTokenRequest req;
    req.set_refresh_token(client_->refresh_token_value());
    gameplatform::auth::v1::TokenPairResponse resp;

    grpc::ClientContext ctx;
    auto status = stub_->RefreshToken(&ctx, req, &resp);
    if (!status.ok()) throw GamePlatformException::from_status(status);

    client_->set_tokens(resp.access_token(), resp.refresh_token(), resp.expires_in());
}

void AuthService::logout() {
    client_->log("logout");

    gameplatform::auth::v1::LogoutRequest req;
    gameplatform::auth::v1::LogoutResponse resp;

    grpc::ClientContext ctx;
    auto status = stub_->Logout(&ctx, req, &resp);
    if (!status.ok()) throw GamePlatformException::from_status(status);

    client_->clear_tokens();
}

} // namespace gameplatform
