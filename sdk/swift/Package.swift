// swift-tools-version:5.9
import PackageDescription

let package = Package(
    name: "GamePlatformSDK",
    platforms: [.iOS(.v13), .macOS(.v12)],
    products: [
        .library(name: "GamePlatformSDK", targets: ["GamePlatformSDK"]),
    ],
    dependencies: [
        .package(url: "https://github.com/grpc/grpc-swift.git", from: "1.23.0"),
        .package(url: "https://github.com/apple/swift-protobuf.git", from: "1.28.0"),
    ],
    targets: [
        .target(
            name: "GamePlatformSDK",
            dependencies: [
                .product(name: "GRPC", package: "grpc-swift"),
                .product(name: "SwiftProtobuf", package: "swift-protobuf"),
            ],
            path: "Sources/GamePlatformSDK"
        ),
    ]
)
