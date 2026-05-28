plugins {
    kotlin("jvm") version "2.1.0"
    id("com.google.protobuf") version "0.9.4"
    `maven-publish`
}

group = "com.gameplatform.sdk"
version = "0.1.0"

java {
    sourceCompatibility = JavaVersion.VERSION_17
    targetCompatibility = JavaVersion.VERSION_17
}

repositories {
    mavenCentral()
}

dependencies {
    // gRPC + Protobuf
    implementation("io.grpc:grpc-kotlin-stub:1.4.1")
    implementation("io.grpc:grpc-protobuf:1.68.0")
    implementation("io.grpc:grpc-okhttp:1.68.0") // Android-friendly transport
    implementation("com.google.protobuf:protobuf-kotlin:4.29.0")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-core:1.9.0")

    // Logging
    implementation("org.slf4j:slf4j-api:2.0.16")
}

// Note: Proto generation is handled by buf CLI via Makefile, not by the protobuf gradle plugin.
// The generated Java/Kotlin sources are placed in src/main/java and src/main/kotlin by buf.

sourceSets {
    main {
        java.srcDirs("src/main/java")
        kotlin.srcDirs("src/main/kotlin")
    }
}
