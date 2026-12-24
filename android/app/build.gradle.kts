// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

plugins {
    id("com.android.application")
}

// The version of the release, such as v0.1.4. The number that Android compares
// must grow with every release, so it is worked out from the same version.
val appVersion = providers.gradleProperty("appVersion").getOrElse("dev").removePrefix("v")
val numbers = Regex("""^(\d+)\.(\d{1,3})\.(\d{1,3})(-.*)?$""").find(appVersion)?.destructured

android {
    namespace = "io.github.khuopio.lfmconnect.app"
    compileSdk = 36

    defaultConfig {
        applicationId = "io.github.khuopio.lfmconnect"
        minSdk = 26 // Android 8; the Makefile builds the shared core for the same
        targetSdk = 36
        versionCode = numbers?.let { (major, minor, fix) ->
            major.toInt() * 1_000_000 + minor.toInt() * 1_000 + fix.toInt()
        } ?: 1
        versionName = appVersion
    }
    bundle {
        language {
            enableSplit = false // the user can change the language in the app
        }
    }
    buildFeatures {
        buildConfig = true
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    lint {
        warningsAsErrors = true
        // Newer versions appear all the time and must not break the build.
        disable += setOf("AndroidGradlePluginVersion", "GradleDependency", "NewerVersionAvailable", "OldTargetApi")
    }
}

// The shared core, which "make android-core" builds from the phone folder.
val core = files("libs/core.aar")

dependencies {
    // No other libraries: AndroidX and Kotlin are Apache-2.0, which does not fit
    // the licence rules. Everything else here is part of Android itself.
    implementation(core)
}

tasks.named("preBuild") {
    val aar = core.singleFile
    doFirst {
        if (!aar.exists()) throw GradleException("Run \"make android-core\" first: $aar is missing.")
    }
}

// Build tools can add libraries by themselves, so check what really goes in.
androidComponents {
    onVariants { variant ->
        val name = variant.name.replaceFirstChar { it.uppercase() }
        val libraries = variant.runtimeConfiguration.incoming.resolutionResult.rootComponent.map { root ->
            root.dependencies.map { it.requested.displayName }
        }
        val check = tasks.register("check${name}Libraries") {
            inputs.property("libraries", libraries)
            doLast {
                val found = inputs.properties["libraries"] as List<*>
                if (found.isNotEmpty()) throw GradleException("Libraries that the licence rules do not allow: $found")
            }
        }
        tasks.matching { it.name == "pre${name}Build" }.configureEach { dependsOn(check) }
    }
}
