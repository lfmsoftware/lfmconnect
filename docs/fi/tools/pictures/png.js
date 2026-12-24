// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

const zlib = require("zlib");

// setDPI writes how large the picture is on paper (pHYs), so that it does not
// fill a page.
function setDPI(png, dpi) {
  const data = Buffer.alloc(13);
  data.write("pHYs", 0, "latin1");
  const perMetre = Math.round(dpi / 0.0254);
  data.writeUInt32BE(perMetre, 4);
  data.writeUInt32BE(perMetre, 8);
  data[12] = 1;
  const chunk = Buffer.alloc(21);
  chunk.writeUInt32BE(9, 0);
  data.copy(chunk, 4);
  chunk.writeUInt32BE(zlib.crc32(data), 17);
  return Buffer.concat([png.subarray(0, 33), chunk, png.subarray(33)]);
}

module.exports = { setDPI };
