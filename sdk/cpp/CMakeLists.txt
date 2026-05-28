cmake_minimum_required(VERSION 3.20)
project(GamePlatformSDK VERSION 0.1.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

find_package(Protobuf REQUIRED)
find_package(gRPC REQUIRED)

# Generated proto sources (populated by buf generate)
file(GLOB_RECURSE PROTO_SRCS "generated/*.cc" "generated/*.cpp")
file(GLOB_RECURSE PROTO_HDRS "generated/*.h")

# SDK wrapper sources
set(SDK_SRCS
    src/gameplatform_client.cpp
    src/auth_service.cpp
    src/game_service.cpp
    src/gameplatform_interceptor.cpp
)

set(SDK_HDRS
    src/gameplatform_client.h
    src/auth_service.h
    src/game_service.h
    src/gameplatform_interceptor.h
    src/gameplatform_error.h
    src/retry.h
)

add_library(gameplatform_sdk STATIC
    ${PROTO_SRCS}
    ${SDK_SRCS}
)

target_include_directories(gameplatform_sdk PUBLIC
    ${CMAKE_CURRENT_SOURCE_DIR}/src
    ${CMAKE_CURRENT_SOURCE_DIR}/generated
    ${Protobuf_INCLUDE_DIRS}
)

target_link_libraries(gameplatform_sdk PUBLIC
    gRPC::grpc++
    protobuf::libprotobuf
)

# Example
add_executable(gameplatform_example example/main.cpp)
target_link_libraries(gameplatform_example PRIVATE gameplatform_sdk)
