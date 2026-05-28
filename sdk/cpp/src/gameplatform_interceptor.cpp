#include "gameplatform_interceptor.h"
#include "gameplatform_client.h"

namespace gameplatform {

GamePlatformInterceptor::GamePlatformInterceptor(GamePlatformClient* client) : client_(client) {}

void GamePlatformInterceptor::Intercept(grpc::experimental::InterceptorBatchMethods* methods) {
    if (methods->QueryInterceptionHookPoint(
            grpc::experimental::InterceptionHookPoints::PRE_SEND_INITIAL_METADATA)) {
        auto* metadata = methods->GetSendInitialMetadata();
        if (metadata && !client_->access_token().empty()) {
            metadata->insert(std::make_pair("authorization",
                "Bearer " + client_->access_token()));
        }
    }
    methods->Proceed();
}

GamePlatformInterceptorFactory::GamePlatformInterceptorFactory(GamePlatformClient* client) : client_(client) {}

grpc::experimental::Interceptor* GamePlatformInterceptorFactory::CreateClientInterceptor(
    grpc::experimental::ClientRpcInfo* /*info*/) {
    return new GamePlatformInterceptor(client_);
}

} // namespace gameplatform
