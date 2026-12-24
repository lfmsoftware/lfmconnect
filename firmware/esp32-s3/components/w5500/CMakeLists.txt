# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later

# Espressif's driver for the W5500, which is two of its components.
set(src ${LFM_DEPS}/esp-eth-drivers)
file(GLOB sources ${src}/w5500/src/*.c ${src}/wiznet_common/src/*.c)
idf_component_register(SRCS ${sources} INCLUDE_DIRS ${src}/w5500/include ${src}/wiznet_common/include
  PRIV_INCLUDE_DIRS ${src}/wiznet_common/src REQUIRES esp_eth PRIV_REQUIRES esp_driver_spi esp_driver_gpio esp_timer)
