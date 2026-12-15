// swift-tools-version: 5.10
import PackageDescription

let package = Package(
    name: "NemaloMac",
    platforms: [
        .macOS(.v14),
    ],
    products: [
        .library(name: "NemaloCore", targets: ["NemaloCore"]),
        .executable(name: "NemaloMac", targets: ["NemaloMac"]),
    ],
    targets: [
        .target(
            name: "NemaloCore",
            path: "Sources/NemaloCore"
        ),
        .executableTarget(
            name: "NemaloMac",
            dependencies: ["NemaloCore"],
            path: "Sources/NemaloMac"
        ),
        .testTarget(
            name: "NemaloCoreTests",
            dependencies: ["NemaloCore"],
            path: "Tests/NemaloCoreTests"
        ),
    ]
)
