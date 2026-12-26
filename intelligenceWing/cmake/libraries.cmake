include(FetchContent)

set(BUILD_SHARED_LIBS OFF CACHE BOOL "" FORCE)
set(CMAKE_POSITION_INDEPENDENT_CODE ON)

FetchContent_Declare(json
  URL https://github.com/nlohmann/json/releases/download/v3.12.0/json.tar.xz
  URL_HASH SHA256=42f6e95cad6ec532fd372391373363b62a14af6d771056dbfc86160e6dfff7aa
  SYSTEM)

FetchContent_Declare(httplib
  URL https://github.com/yhirose/cpp-httplib/archive/refs/tags/v0.72.0.tar.gz
  URL_HASH SHA256=9de44ef21c61ed0ab09d2f3d3ee31fb3d51b7c2926c6da4623f409df8ba2f510
  SOURCE_SUBDIR do-not-configure
  SYSTEM)

FetchContent_Declare(sqlite
  URL https://sqlite.org/2026/sqlite-amalgamation-3550000.zip
  URL_HASH SHA256=c3408626159420e3096ff78825648787eb92e3e1250ecbae1ea096cfeb1fd782
  SYSTEM)

set(USE_OPENMP OFF CACHE BOOL "" FORCE)
set(BUILD_CLI OFF CACHE BOOL "" FORCE)
set(BUILD_STATIC_LIB ON CACHE BOOL "" FORCE)
set(INSTALL_HEADERS OFF CACHE BOOL "" FORCE)
FetchContent_Declare(lightgbm
  URL https://github.com/microsoft/LightGBM/releases/download/v4.7.0/lightgbm-4.7.0.tar.gz
  URL_HASH SHA256=f8e20f682c9aabd000bcf4a7ed8aa6f473c1adfecccae34ec24e823d156f4af0
  EXCLUDE_FROM_ALL
  SYSTEM)

set(LLAMA_BUILD_COMMON OFF CACHE BOOL "" FORCE)
set(LLAMA_BUILD_TESTS OFF CACHE BOOL "" FORCE)
set(LLAMA_BUILD_TOOLS OFF CACHE BOOL "" FORCE)
set(LLAMA_BUILD_EXAMPLES OFF CACHE BOOL "" FORCE)
set(LLAMA_BUILD_SERVER OFF CACHE BOOL "" FORCE)
set(LLAMA_BUILD_APP OFF CACHE BOOL "" FORCE)
set(LLAMA_OPENSSL OFF CACHE BOOL "" FORCE)
set(GGML_NATIVE OFF CACHE BOOL "" FORCE)
set(GGML_METAL OFF CACHE BOOL "" FORCE)
set(GGML_BLAS OFF CACHE BOOL "" FORCE)
set(GGML_ACCELERATE OFF CACHE BOOL "" FORCE)
set(GGML_OPENMP OFF CACHE BOOL "" FORCE)
set(GGML_LLAMAFILE OFF CACHE BOOL "" FORCE)
foreach(extension AVX AVX2 AVX_VNNI AVX512 FMA F16C BMI2)
  set(GGML_${extension} OFF CACHE BOOL "" FORCE)
endforeach()
FetchContent_Declare(llama
  URL https://github.com/ggml-org/llama.cpp/archive/refs/tags/v1.2.0.tar.gz
  URL_HASH SHA256=37b7738ab4410424bc0534720c39b9cfd0157f2ee99f971b2428f512c386f895
  EXCLUDE_FROM_ALL
  SYSTEM)

FetchContent_MakeAvailable(json httplib sqlite lightgbm llama)
set_target_properties(_lightgbm PROPERTIES ARCHIVE_OUTPUT_DIRECTORY ${CMAKE_BINARY_DIR}/lightgbm)

add_library(sqlite3 STATIC ${sqlite_SOURCE_DIR}/sqlite3.c)
target_include_directories(sqlite3 SYSTEM PUBLIC ${sqlite_SOURCE_DIR})
target_compile_definitions(sqlite3 PUBLIC SQLITE_THREADSAFE=1 SQLITE_DQS=0)
target_link_libraries(sqlite3 PUBLIC ${CMAKE_DL_LIBS})

add_library(httplib INTERFACE)
target_include_directories(httplib SYSTEM INTERFACE ${httplib_SOURCE_DIR})
if(WIN32)
  target_link_libraries(httplib INTERFACE ws2_32)
endif()

set(BGE_FILE ${CMAKE_BINARY_DIR}/files/bge-small-en-v1.5-q8_0.gguf)
file(DOWNLOAD
  https://huggingface.co/ggml-org/bge-small-en-v1.5-Q8_0-GGUF/resolve/f2068edd9b54f2a369549ccc71f70ed273a2a801/bge-small-en-v1.5-q8_0.gguf
  ${BGE_FILE}
  EXPECTED_HASH SHA256=f046db1dc724cf4f6f0a0c5917e922823b73eb1d27b8f9a9c2797f7866974804)

if(INTELLIGENCE_TESTS)
  FetchContent_Declare(doctest
    URL https://github.com/doctest/doctest/archive/refs/tags/v2.5.3.tar.gz
    URL_HASH SHA256=174ebc4e769928959614789c5b4e9c3d0a0f81a62bb608756b127bfebfb21331
    SOURCE_SUBDIR do-not-configure
    SYSTEM)
  FetchContent_MakeAvailable(doctest)
endif()
