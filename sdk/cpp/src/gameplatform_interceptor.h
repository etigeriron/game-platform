#pragma once
#include <grpcpp/grpcpp.h>
#include <memory>

namespace gameplatform {

class GamePlatformClient;

class GamePlatformInterceptor : public grpc::experimental::Interceptor {
public:
    explicit GamePlatformInterceptor(GamePlatformClient* client);
    void Intercept(grpc::experimental::InterceptorBatchMethods* methods) override;

private:
    GamePlatformClient* client_;
};

class GamePlatformInterceptorFactory : public grpc::experimental::ClientInterceptorFactoryInterface {
public:
    explicit GamePlatformInterceptorFactory(GamePlatformClient* client);
    grpc::experimental::Interceptor* CreateClientInterceptor(
        grpc::experimental::ClientRpcInfo* info) override;

private:
    GamePlatformClient* client_;
};

} // namespace gameplatform
