# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later

set(sources main.c identity.c net.c enrol.c radio.c setup.c console.c)
if(CONFIG_LFM_SIMULATED)
  list(APPEND sources port_sim.c)
else()
  list(APPEND sources port_board.c)
endif()
idf_component_register(SRCS ${sources}
  PRIV_REQUIRES bootloader_support core opus wolfssl w5500 esp_eth esp_netif esp_event esp_timer lwip nvs_flash
  esp_driver_gpio esp_driver_gptimer esp_driver_i2c esp_driver_i2s esp_driver_spi esp_driver_uart esp_driver_usb_serial_jtag)
# The clock must never be set to a time before the build.
string(TIMESTAMP now %s UTC)
target_compile_definitions(${COMPONENT_LIB} PRIVATE LFM_BUILD_TIME=${now}LL LFM_VERSION="${PROJECT_VER}")
target_compile_options(${COMPONENT_LIB} PRIVATE -Wall -Wextra -Wno-unused-parameter)
