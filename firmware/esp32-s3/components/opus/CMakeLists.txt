# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later

# libopus, fixed point.
set(src ${LFM_DEPS}/opus)
function(sources file variable out)
  file(READ ${src}/${file} text)
  string(REPLACE "\\\n" " " text "${text}")
  string(REGEX MATCH "(^|\n)${variable} *=([^\n]*)" line "${text}")
  string(REGEX REPLACE "(^|\n)${variable} *=" "" line "${line}")
  separate_arguments(names UNIX_COMMAND "${line}")
  list(TRANSFORM names PREPEND ${src}/)
  set(${out} ${names} PARENT_SCOPE)
endfunction()
if(NOT CMAKE_BUILD_EARLY_EXPANSION)
  sources(celt_sources.mk CELT_SOURCES celt)
  sources(silk_sources.mk SILK_SOURCES silk)
  sources(silk_sources.mk SILK_SOURCES_FIXED fixed)
  sources(opus_sources.mk OPUS_SOURCES opus)
endif()
idf_component_register(SRCS ${celt} ${silk} ${fixed} ${opus} INCLUDE_DIRS ${src}/include
  PRIV_INCLUDE_DIRS ${src} ${src}/celt ${src}/silk ${src}/silk/fixed ${src}/src)
target_compile_definitions(${COMPONENT_LIB} PRIVATE OPUS_BUILD FIXED_POINT=1 DISABLE_FLOAT_API VAR_ARRAYS=1
  HAVE_LRINTF HAVE_LRINT PACKAGE_VERSION="1.6.1")
target_compile_options(${COMPONENT_LIB} PRIVATE -O3 -w)
