# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later

"""Writes good input for the fuzz targets to start from: seeds.py FOLDER"""

import base64
import json
import os
import random
import struct
import sys


def write(target, name, data):
    folder = os.path.join(sys.argv[1], target)
    os.makedirs(folder, exist_ok=True)
    with open(os.path.join(folder, name), "wb") as f:
        f.write(data)


def b64(data):
    return base64.b64encode(data).decode()


def message(kind, data):
    return struct.pack(">BH", kind, len(data)) + data


settings = {"profile": "cm119-allstar", "card": "esp32-s3", "rxLevel": 45, "txLevel": 35,
            "rxBoost": True, "squelchHigh": True, "duplex": False}
radios = [{"id": "r1", "settings": settings, "talkLimit": 60},
          {"id": "r\\u003c2", "settings": {"profile": "x", "card": "y", "rxLevel": 101}}]
write("setup", "radios", json.dumps({"radios": radios, "watch": True, "report": True}).encode())

write("radio", "messages", b"".join(message(0, json.dumps(m).encode()) for m in (
    {"beat": {"tick": 1, "spurt": 7, "n": 1}},
    {"media": {"port": 8443, "id": b64(bytes(8)), "toControl": b64(b"a" * 32), "toNode": b64(b"b" * 32)}},
    {"setChannel": 2})))
rand = random.Random(1)
for kind in range(0, 256, 5):  # every kind of Opus packet, with noise in it
    opus = bytes([kind, 3]) + rand.randbytes(120)
    write("radio", f"tcp{kind}", message(2, opus) * 4)
    packet = bytes([3, 1, 0, 7, 2, 60]) + opus
    write("radio", f"udp{kind}", message(3, packet) * 3 + message(1, bytes([12]) + packet) + message(4, b"\1" * 9))

code = {"a": "[::1]:8444", "c": b64(b"c" * 32), "r": "n", "t": "AAAA", "e": 1882000000}
write("core", "code", b"\0" + base64.urlsafe_b64encode(json.dumps(code).encode()))
write("core", "date", b"\0Thu, 24 Dec 2026 10:57:01 GMT")
write("core", "json", b'\1{"a":["b\\n\\u0026",{"c":[1,2]}],"b":"AAA="}')
packet = bytes([2, 1, 1, 7, 3, 5]) + b"hellocopy"
write("core", "packet", b"\2" + packet)
write("core", "sorter", b"\3" + (bytes([5, 20]) + packet) * 5)

write("net", "answer", b"\3HTTP/1.1 200 OK\r\nDate: Thu, 24 Dec 2026 10:57:01 GMT\r\nContent-Length: 5\r\n\r\nhello")
write("net", "messages", b"\0\x81\x05hello\x82\x7e\x01\x00" + b"z" * 256 + b"\x89\x01a\x88\x00")
