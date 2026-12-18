cmake_minimum_required(VERSION 3.20)
project(DagorServerCoreProto VERSION 0.1.0 LANGUAGES CXX)

option(DAGOR_PROTO_BUILD_TESTS "Build C++ codec tests" ON)
add_library(dagor_proto STATIC
  src/proto/byte_io.cpp
  src/proto/framing.cpp
  src/proto/dump.cpp
  src/proto/c_api.cpp
)
target_compile_features(dagor_proto PUBLIC cxx_std_20)
target_include_directories(dagor_proto PUBLIC ${CMAKE_CURRENT_SOURCE_DIR}/src/proto ${CMAKE_CURRENT_SOURCE_DIR}/include)
set_target_properties(dagor_proto PROPERTIES CXX_EXTENSIONS OFF POSITION_INDEPENDENT_CODE ON)
if(MSVC)
  target_compile_options(dagor_proto PRIVATE /W4 /permissive-)
else()
  target_compile_options(dagor_proto PRIVATE -Wall -Wextra -Wpedantic -Wconversion)
endif()

add_executable(proto_bench src/proto/proto_bench.cpp)
target_link_libraries(proto_bench PRIVATE dagor_proto)
if(DAGOR_PROTO_BUILD_TESTS)
  enable_testing()
  add_executable(proto_tests src/proto/proto_tests.cpp)
  target_link_libraries(proto_tests PRIVATE dagor_proto)
  add_test(NAME proto_tests COMMAND proto_tests)
  add_test(NAME proto_bench_self_test COMMAND proto_bench --self-test)
endif()
