plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "dev.akari.ide"
    compileSdk = 35

    defaultConfig {
        applicationId = "dev.akari.ide"
        minSdk = 26
        targetSdk = 35
        versionCode = 1
        versionName = "0.2.0"
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = "17"
    }

    // The shared React/Monaco frontend is built by Vite and packaged as-is.
    sourceSets["main"].assets.srcDirs("../../frontend/dist")

    lint {
        abortOnError = false
    }
}

dependencies {
    implementation("androidx.documentfile:documentfile:1.0.1")
    implementation("androidx.webkit:webkit:1.12.1")
}
