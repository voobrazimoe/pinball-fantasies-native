cmake_minimum_required(VERSION 3.22.1)
project(pinball_android LANGUAGES C CXX)

find_package(game-activity REQUIRED CONFIG)
find_package(oboe REQUIRED CONFIG)

# The game's build passes the folder with its engine, <abi>/libpfengine.so, and
# the tag of its diagnostic log.
if(NOT PF_ENGINE_DIR)
    message(FATAL_ERROR "PF_ENGINE_DIR must name the folder with the built engines")
endif()
add_library(pfengine SHARED IMPORTED)
set_target_properties(pfengine PROPERTIES
    IMPORTED_NO_SONAME TRUE
    IMPORTED_LOCATION "${PF_ENGINE_DIR}/${ANDROID_ABI}/libpfengine.so")
add_library(pinball_android SHARED main.cpp engine_host.cpp audio_host.cpp)
target_include_directories(pinball_android PRIVATE "${CMAKE_CURRENT_SOURCE_DIR}/../../../hostabi")
if(PF_LOG_TAG)
    target_compile_definitions(pinball_android PRIVATE "PF_LOG_TAG=\"${PF_LOG_TAG}\"")
endif()
# Optional: the folder with the game's game.h, the one of the macOS host. Its
# PF_GAME_LOGICAL_HEIGHT gives the shape of frames without square pixels.
if(PF_GAME_DIR)
    target_include_directories(pinball_android PRIVATE "${PF_GAME_DIR}")
    target_compile_definitions(pinball_android PRIVATE PF_GAME_HEADER)
endif()

target_compile_features(pinball_android PRIVATE cxx_std_17)
target_compile_options(pinball_android PRIVATE -Wall -Wextra -Werror)
target_link_options(pinball_android PRIVATE
    "LINKER:-u,GameActivity_onCreate"
    "LINKER:-u,Java_com_google_androidgamesdk_GameActivity_initializeNativeCode"
    "LINKER:-z,max-page-size=16384"
    "LINKER:-z,common-page-size=16384")

target_link_libraries(pinball_android PRIVATE
    pfengine
    oboe::oboe
    android
    dl
    c++
    EGL
    GLESv2
    game-activity::game-activity_static
    log)
