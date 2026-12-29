#!/usr/bin/env python3
"""Independent Decimal direct arithmetic against two explicit fixture witnesses."""
import json
import math
import sys
from decimal import Decimal as D, localcontext

def look(path):
    with open(path, encoding="utf-8") as file:
        return json.load(file)

def close(got, expected):
    assert got is not None
    assert math.isclose(got, float(expected), abs_tol=1e-10, rel_tol=1e-10), (got, expected)

def main():
    syn, model = map(look, sys.argv[1:])
    assert syn["evidence_class"] == model["evidence_class"] == "UNVERIFIED_TRACK_INPUT_NUMERICAL_REFERENCE"
    assert len(syn["samples"]) == 7 and len(model["samples"]) == 8
    for result in (syn, model):
        for index in (0,-1):
            s = result["samples"][index]
            assert s["track_status"] == s["hz_reference"]["status"] == "UNKNOWN"
            assert s["left_row"] is None and s["right_row"] is None
            assert s["temperature_k"] is None
    with localcontext() as ctx:
        ctx.prec = 40
        for s, l, status in zip(syn["samples"][1:-1], map(D,(".25",".5","1","2","4")), ("OUTSIDE_OUTER_EDGE","WITHIN_REFERENCE","WITHIN_REFERENCE","INSIDE_INNER_EDGE","INSIDE_INNER_EDGE")):
            close(s["luminosity_solar"], l)
            close(s["hz_reference"]["inner_au"], (l/D("1.107")).sqrt())
            close(s["hz_reference"]["outer_au"], (l/D(".356")).sqrt())
            assert s["hz_reference"]["status"] == status
        for s, temp, loglum in zip(model["samples"][1:-1], (4397,4397,4397,4396.5,4396,4396), map(D,(".508",".5055",".503",".498",".493",".488"))):
            close(s["temperature_k"], temp)
            close(s["log_luminosity_solar"],loglum)
            close(s["luminosity_solar"], D(10)**loglum)
            assert s["hz_reference"]["status"] == "UNKNOWN" and s["hz_reference"]["inner_au"] is None
            assert s["phase"] == "UNKNOWN"
    print("PASS 15 fixture sample witnesses: 11 numeric, 4 nonextrapolation; source-derived phase UNKNOWN")
if __name__ == "__main__":
    main()
