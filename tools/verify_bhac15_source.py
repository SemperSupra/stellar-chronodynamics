#!/usr/bin/env python3
"""Read-only public reference check. Do not retain or redistribute full source file."""
import hashlib
import json
from urllib.request import urlopen
from decimal import Decimal as D

URL = "https://zenodo.org/records/15729114/files/BHAC15-M1p000.txt?download=1"
MD5 = "2f7570cb8e6aa9f3daed18e5bee7b91c"  # Published catalog identity, not security authentication.
LIMIT = 128 * 1024

def main():
    with urlopen(URL,timeout=25) as resp:
        body = resp.read(LIMIT+1)
    assert len(body) <= LIMIT, "oversize download"
    assert hashlib.md5(body).hexdigest() == MD5, "published checksum mismatch"
    first = body.decode("ascii").splitlines()
    rows = []
    for line in first:
        cols = line.split()
        if not cols:
            continue
        try:
            values = list(map(D, cols[:4]))
        except Exception:
            continue
        if len(values) != 4:
            continue
        assert values[0] == D(1), "wrong mass"
        rows.append(values[1:])
        if len(rows) == 4:
            break
    with open("fixtures/stellartrack-bhac15-excerpt.json",encoding="utf-8") as file:
        expected = json.load(file,parse_float=D)
    assert len(rows) == len(expected["rows"]) == 4
    for actual, expected_row in zip(rows,expected["rows"]):
        expected_values = [D(expected_row[key]) for key in ("log_age_years","temperature_k","log_luminosity_solar")]
        assert actual == expected_values, (actual,expected_values)
    print("PASS exact Zenodo MD5 and 4 source data rows; SHA256", hashlib.sha256(body).hexdigest(), "bytes",len(body))
if __name__ == "__main__":
    main()
