# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later

file(GLOB sources ${CMAKE_CURRENT_LIST_DIR}/*.c)
idf_component_register(SRCS ${sources} INCLUDE_DIRS include)
target_compile_options(${COMPONENT_LIB} PRIVATE -Wall -Wextra)
