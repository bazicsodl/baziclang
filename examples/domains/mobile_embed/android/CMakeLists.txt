cmake_minimum_required(VERSION 3.22)
project(bazic_mobile_jni C)

add_library(bazic_core STATIC IMPORTED)
set_target_properties(bazic_core PROPERTIES
    IMPORTED_LOCATION "${CMAKE_CURRENT_SOURCE_DIR}/../libbazic_core.a"
    INTERFACE_INCLUDE_DIRECTORIES "${CMAKE_CURRENT_SOURCE_DIR}/.."
)

add_library(bazic_mobile_jni SHARED jni_bridge.c)
target_link_libraries(bazic_mobile_jni bazic_core log m)
