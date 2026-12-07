"""Reproduce currency facts from a pinned Apache-2.0 Go source.

The selected active code membership and publication date are read from the
official List One XML, used locally only. Numeric codes and minor-unit
values come from the separately licensed Moov source. CI compares the
result against SIX, including explicitly non-applicable units.
"""
import pathlib
import re
import sys
import xml.etree.ElementTree as ET

source = pathlib.Path(sys.argv[1]).read_bytes()
xml = pathlib.Path(sys.argv[2]).read_bytes()
if len(source) > 2 << 20 or len(xml) > 2 << 20:
    raise ValueError("reference too large")
rows = {}
for code, numeric, digits in re.findall(
    r'Code: "([A-Z]{3})", NumericCode: "(\d{3})", Name: "[^"]*", DecimalPlaces: (\d+)',
    source.decode(),
):
    entry = (numeric, int(digits))
    if code in rows and rows[code] != entry:
        raise ValueError("conflicting licensed entry: " + code)
    rows[code] = entry
root = ET.fromstring(xml)
version = root.attrib["Pblshd"]
if not re.fullmatch(r"\d{4}-\d{2}-\d{2}", version):
    raise ValueError("invalid publication date")
codes = sorted({
    node.text for node in root.findall("./CcyTbl/CcyNtry/Ccy")
    if node.text and node.text not in {"XXX", "XTS"}
})
if not 150 <= len(codes) <= 250:
    raise ValueError("invalid active code count")
not_applicable = set("XAG XAU XBA XBB XBC XBD XDR XPD XPT XSU XUA".split())
if not not_applicable.issubset(codes):
    raise ValueError("review non-applicable unit policy")
print("// Code generated from Apache-2.0 Moov iso4217 metadata; DO NOT EDIT.")
print("// Source: moov-io/iso4217 commit b61e810c51486036ee4494916d4ffe81d1f61e7e.")
print("// Active ISO codes selected by the " + version + " List One membership policy.")
print("// Special units without applicable minor units use -1 rather than Moov's 0.")
print("// SPDX-License-Identifier: Apache-2.0")
print("package registry\n")
print('const CurrencyVersion = "' + version + '"\n')
print("type currencyRecord struct {\n\tnumeric string\n\tunits   int\n}\n")
print("var currencyTable = map[string]currencyRecord{")
for code in codes:
    numeric, digits = rows[code]
    if code in not_applicable:
        if digits != 0:
            raise ValueError("review non-applicable minor unit: " + code)
        digits = -1
    print(f'\t"{code}": {{"{numeric}", {digits}}},')
print("}")
