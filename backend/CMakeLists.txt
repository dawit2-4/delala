
cmake_minimum_required(VERSION 3.20)

project(delala-backend
    VERSION 1.0.0
    DESCRIPTION "Delala Real Estate Marketplace Backend"
    LANGUAGES CXX
)

# ============================================================
# C++ CONFIGURATION
# ============================================================

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

if(NOT CMAKE_BUILD_TYPE)
    set(CMAKE_BUILD_TYPE Release CACHE STRING "Build type" FORCE)
endif()

# ============================================================
# BUILD OPTIONS
# ============================================================

option(BUILD_TESTING "Build unit tests" OFF)

# ============================================================
# COMPILER WARNINGS AND OPTIMIZATION
# ============================================================

if(CMAKE_CXX_COMPILER_ID MATCHES "GNU|Clang")

    add_compile_options(
        -Wall
        -Wextra
        -Wpedantic
        -Wconversion
        -Wsign-conversion
    )

    if(CMAKE_BUILD_TYPE STREQUAL "Debug")

        add_compile_options(
            -g
            -O0
            -fno-omit-frame-pointer
            -fsanitize=address
        )

        add_link_options(
            -fsanitize=address
        )

    else()

        add_compile_options(
            -O3
            -DNDEBUG
        )

    endif()

elseif(MSVC)

    add_compile_options(
        /W4
        /permissive-
    )

    if(CMAKE_BUILD_TYPE STREQUAL "Debug")

        add_compile_options(
            /MDd
            /Zi
            /Ob0
            /Od
        )

    else()

        add_compile_options(
            /MD
            /O2
        )

    endif()

endif()

# ============================================================
# DEPENDENCY DISCOVERY
# ============================================================

find_package(PkgConfig REQUIRED)

# PostgreSQL
find_package(PostgreSQL REQUIRED)

# OpenSSL
find_package(OpenSSL REQUIRED)

# JSON
find_package(nlohmann_json CONFIG REQUIRED)

# fmt
find_package(fmt CONFIG REQUIRED)

# libsodium
pkg_check_modules(
    SODIUM
    REQUIRED
    IMPORTED_TARGET
    libsodium
)

# Drogon
pkg_check_modules(
    DROGON
    REQUIRED
    IMPORTED_TARGET
    libdrogon
)

# JWT-C++ (header-only library)
find_path(
    JWT_CPP_INCLUDE_DIR
    NAMES jwt-cpp/jwt.h
    PATHS
        /usr/local/include
        /usr/include
    REQUIRED
)

# ============================================================
# PROJECT INCLUDE PATH
# ============================================================

set(PROJECT_INCLUDE_DIR
    "${CMAKE_CURRENT_SOURCE_DIR}/src"
)

# ============================================================
# DOMAIN SOURCE FILES
# ============================================================

file(GLOB_RECURSE DOMAIN_SOURCES
    CONFIGURE_DEPENDS
    "${CMAKE_CURRENT_SOURCE_DIR}/src/domain/*.cpp"
)

# ============================================================
# APPLICATION SOURCE FILES
# ============================================================

file(GLOB_RECURSE APPLICATION_SOURCES
    CONFIGURE_DEPENDS
    "${CMAKE_CURRENT_SOURCE_DIR}/src/application/*.cpp"
)

# ============================================================
# INFRASTRUCTURE SOURCE FILES
# ============================================================

file(GLOB_RECURSE INFRASTRUCTURE_SOURCES
    CONFIGURE_DEPENDS
    "${CMAKE_CURRENT_SOURCE_DIR}/src/infrastructure/*.cpp"
)

# ============================================================
# PRESENTATION SOURCE FILES
# ============================================================

file(GLOB_RECURSE PRESENTATION_SOURCES
    CONFIGURE_DEPENDS
    "${CMAKE_CURRENT_SOURCE_DIR}/src/presentation/*.cpp"
)

# ============================================================
# MAIN SOURCE
# ============================================================

set(MAIN_SOURCE
    "${CMAKE_CURRENT_SOURCE_DIR}/src/main.cpp"
)

if(NOT EXISTS "${MAIN_SOURCE}")
    message(FATAL_ERROR "Missing application entry point: src/main.cpp")
endif()

# ============================================================
# DOMAIN LIBRARY
# ============================================================

add_library(domain STATIC
    ${DOMAIN_SOURCES}
)

target_include_directories(domain
    PUBLIC
        ${PROJECT_INCLUDE_DIR}
)

target_link_libraries(domain
    PUBLIC
        nlohmann_json::nlohmann_json
        fmt::fmt
)

# ============================================================
# APPLICATION LIBRARY
# ============================================================

add_library(application STATIC
    ${APPLICATION_SOURCES}
)

target_include_directories(application
    PUBLIC
        ${PROJECT_INCLUDE_DIR}
)

target_link_libraries(application
    PUBLIC
        domain
)

# ============================================================
# INFRASTRUCTURE LIBRARY
# ============================================================

add_library(infrastructure STATIC
    ${INFRASTRUCTURE_SOURCES}
)

target_include_directories(infrastructure
    PUBLIC
        ${PROJECT_INCLUDE_DIR}
        ${JWT_CPP_INCLUDE_DIR}
)

target_link_libraries(infrastructure
    PUBLIC
        application
        PostgreSQL::PostgreSQL
        PkgConfig::SODIUM
        OpenSSL::Crypto
        OpenSSL::SSL
        nlohmann_json::nlohmann_json
        PkgConfig::DROGON
        fmt::fmt
)

# ============================================================
# PRESENTATION LIBRARY
# ============================================================

add_library(presentation STATIC
    ${PRESENTATION_SOURCES}
)

target_include_directories(presentation
    PUBLIC
        ${PROJECT_INCLUDE_DIR}
)

target_link_libraries(presentation
    PUBLIC
        infrastructure
        PkgConfig::DROGON
)

# ============================================================
# MAIN EXECUTABLE
# ============================================================

add_executable(delala-backend
    ${MAIN_SOURCE}
)

target_include_directories(delala-backend
    PRIVATE
        ${PROJECT_INCLUDE_DIR}
)

target_link_libraries(delala-backend
    PRIVATE
        presentation
        PkgConfig::DROGON
        PostgreSQL::PostgreSQL
        PkgConfig::SODIUM
        OpenSSL::Crypto
        OpenSSL::SSL
        nlohmann_json::nlohmann_json
        fmt::fmt
)

# ============================================================
# TESTING
# ============================================================

if(BUILD_TESTING)

    enable_testing()

    file(GLOB_RECURSE TEST_SOURCES
        CONFIGURE_DEPENDS
        "${CMAKE_CURRENT_SOURCE_DIR}/tests/*.cpp"
    )

    if(TEST_SOURCES)

        find_package(GTest REQUIRED)

        add_executable(run_tests
            ${TEST_SOURCES}
        )

        target_include_directories(run_tests
            PRIVATE
                ${PROJECT_INCLUDE_DIR}
        )

        target_link_libraries(run_tests
            PRIVATE
                domain
                application
                infrastructure
                GTest::gtest
                GTest::gtest_main
                PostgreSQL::PostgreSQL
                PkgConfig::SODIUM
                OpenSSL::Crypto
                nlohmann_json::nlohmann_json
                fmt::fmt
        )

        add_test(
            NAME delala_unit_tests
            COMMAND run_tests
        )

    else()

        message(STATUS "No test source files found.")

    endif()

endif()

# ============================================================
# INSTALL
# ============================================================

install(
    TARGETS delala-backend
    RUNTIME DESTINATION bin
)

# ============================================================
# CONFIGURATION FILE
# ============================================================

configure_file(
    "${CMAKE_CURRENT_SOURCE_DIR}/config.json"
    "${CMAKE_CURRENT_BINARY_DIR}/config.json"
    COPYONLY
)

# ============================================================
# BUILD SUMMARY
# ============================================================

message(STATUS "============================================")
message(STATUS "Delala Backend Configuration")
message(STATUS "============================================")
message(STATUS "Project Version: ${PROJECT_VERSION}")
message(STATUS "C++ Standard: ${CMAKE_CXX_STANDARD}")
message(STATUS "Build Type: ${CMAKE_BUILD_TYPE}")
message(STATUS "Build Tests: ${BUILD_TESTING}")
message(STATUS "PostgreSQL: ${PostgreSQL_VERSION}")
message(STATUS "JWT-C++ Include: ${JWT_CPP_INCLUDE_DIR}")
message(STATUS "============================================")
