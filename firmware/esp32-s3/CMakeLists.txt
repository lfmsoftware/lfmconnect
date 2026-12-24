# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later

cmake_minimum_required(VERSION 3.22)
if(NOT DEFINED LFM_DEPS)
  set(LFM_DEPS ${CMAKE_CURRENT_LIST_DIR}/deps)
endif()
set(EXTRA_COMPONENT_DIRS ${CMAKE_CURRENT_LIST_DIR}/core)
set(COMPONENTS main)
include($ENV{IDF_PATH}/tools/cmake/project.cmake)
if(DEFINED ENV{LFM_VERSION})
  set(PROJECT_VER $ENV{LFM_VERSION})
else()
  set(PROJECT_VER dev)
endif()
project(lfm-node-esp32s3)
