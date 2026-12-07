"""Reproduce the CLDR subdivision snapshot from reviewed local XML."""
import pathlib
import re
import sys
import xml.etree.ElementTree as ET

source = pathlib.Path(sys.argv[1]).read_bytes()
if len(source) > 2 << 20:
    raise ValueError("reference too large")
registry = pathlib.Path("internal/registry/registry.go").read_text()
countries = set(re.search(r'const Alpha2 = "([^"]+)"', registry)[1].split())
root = ET.fromstring(source)
node = root.find("./idValidity/id[@type='subdivision'][@idStatus='regular']")
if node is None:
    raise ValueError("missing regular subdivision data")
codes = []
for token in "".join(node.itertext()).split():
    parts = token.split("~")
    if len(parts) == 1:
        codes.append(token)
    elif len(parts) == 2 and len(parts[1]) == 1 and parts[0][-1] <= parts[1]:
        codes.extend(parts[0][:-1] + chr(n) for n in range(ord(parts[0][-1]), ord(parts[1]) + 1))
    else:
        raise ValueError("unsupported CLDR range")
if len(codes) != len(set(codes)) or not 4000 <= len(codes) <= 10000:
    raise ValueError("invalid snapshot")
codes = sorted(
    code[:2].upper() + "-" + code[2:].upper()
    for code in codes
    if re.fullmatch(r"[a-z]{2}[a-z0-9]{1,3}", code) and code[:2].upper() in countries
)
print("// Code generated from Unicode CLDR release-49 subdivision validity; DO NOT EDIT.")
print("// SPDX-License-Identifier: Unicode-3.0")
print("package registry\n")
print('const SubdivisionVersion = "CLDR release-49"\n')
print("const subdivisionCodes = `")
for i in range(0, len(codes), 12):
    print(" ".join(codes[i:i + 12]))
print("`")
