"""Read-only comparison of frozen R018 and Atlas #28. No ledger is rewritten."""
import argparse
import copy
import hashlib
import json
from pathlib import Path

FROZEN = "4a5fad45a2899732a4eefc3a3272eaab26b000c4654db19e58f5841aaf3dfd68"
ATLAS = "a167a3795f5d80b2527c0a582b53e04f398ebdc61c97daf023be8e9ce767d764"


def require(condition, label):
    if not condition:
        raise ValueError(label)


def pinned(path, digest):
    raw = path.read_bytes()
    require(hashlib.sha256(raw).hexdigest() == digest, f"unrecognized input {path.name}")
    return json.loads(raw)


def index(rows):
    by_id = {r["id"]: r for r in rows}
    require(len(by_id) == len(rows), "duplicate id")
    return by_id


def scope(row):
    return row["site"], row["civ"]


def project(frozen, atlas):
    for field in ("events", "records", "ledger_sha256"):
        require(frozen[field] == atlas[field], "authored " + field)
    require(set(index(frozen["stars"])) == set(index(atlas["stars"])), "star identities")
    causes = index(atlas["relief"]["events"])
    civic = index(atlas["civic"])
    law = index(atlas["law"]["entries"])
    copies = index(atlas["copies"])
    require(not (law.keys() & civic.keys() or copies.keys() & (law.keys() | civic.keys())),
            "carrier identity collision")
    types = {"SHORTAGE": ["PETITION", "EMERGENCY_ACT", "DISSENT"],
             "RELIEF": ["RECEIPT"], "RECOVER": ["SUNSET"]}
    expected = [(event["id"], kind) for event in causes.values()
                for kind in types.get(event["type"], [])]
    previous = None
    local_tail = {}
    local_links = {}
    cross = 0
    for row in civic.values():
        require(row["previous"] == (previous and previous["id"]), "global append link")
        if previous:
            require(previous["year"] <= row["year"], "global chronology")
            cross += int(scope(previous) != scope(row))
        event = causes[row["cause"]]
        recipient = event["recipient"] if event["type"] == "RELIEF" else event["civ"]
        require(scope(row) == (event["site"], recipient) and row["year"] == event["year"],
                "cause scope or time")
        # This is the last observed local entry, with no inference of legal authority.
        local_links[row["id"]] = local_tail.get(scope(row))
        local_tail[scope(row)] = row["id"]
        previous = row
    require(sorted(expected) == sorted((r["cause"], r["type"]) for r in civic.values()),
            "cause coverage")
    for carrier in copies.values():
        require(set(carrier) == {"author","branch","civ","depart","id","root","site",
                                 "source","text","type","written","year"}, "carrier schema")
        roots = {"coupled": civic, "authored": law}.get(carrier["branch"], {})
        require(carrier["root"] in roots, "carrier branch")
        root = roots[carrier["root"]]
        require((carrier["source"], carrier["author"], carrier["text"], carrier["written"]) ==
                (root["site"], root["civ"], root["text"], root["year"]), "carrier provenance")
        require(carrier["written"] <= carrier["depart"] < carrier["year"], "carrier chronology")
    require(all(h["phase"] == "UNKNOWN" for h in atlas["population"]["hosts"]), "phase promotion")
    result = {
        "events": len(frozen["events"]), "settlement_records": len(frozen["records"]),
        "civic_rows": len(civic), "global_links": len(civic)-1,
        "global_cross_scope_links": cross, "site_polity_scopes": len(local_tail),
        "local_links": sum(v is not None for v in local_links.values()),
        "local_links_skipping_other_scopes": sum(
            v is not None and civic[k]["previous"] != v for k,v in local_links.items()),
        "carriers": len(copies), "adoption_inferred": False,
        "unknown_host_phases": len(atlas["population"]["hosts"]),
        "scope": "identity and chronology only, no scientific or legal promotion"
    }
    return result, local_links


def controls(frozen, atlas):
    probes = [
        ("events", "text", "changed", "authored events"),
        ("records", "edition", -1, "authored records"),
        ("civic", "previous", "invented", "global append link"),
        ("civic", "civ", "foreign", "cause scope or time"),
        ("civic", "type", "ADOPTED", "cause coverage"),
        ("copies", "text", "changed", "carrier provenance"),
        ("copies", "year", -1000000, "carrier chronology"),
        ("copies", "adopted", True, "carrier schema")
    ]
    for field, key, value, reason in probes:
        trial = copy.deepcopy(atlas)
        trial[field][0][key] = value
        try:
            project(frozen, trial)
        except ValueError as err:
            require(str(err) == reason, "unexpected refusal " + str(err))
        else:
            raise ValueError("missed mutation " + reason)
    return [p[-1] for p in probes]


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("frozen", type=Path)
    parser.add_argument("atlas", type=Path)
    parser.add_argument("--links", action="store_true", help="include derived local previous IDs")
    args = parser.parse_args()
    try:
        frozen, atlas = pinned(args.frozen, FROZEN), pinned(args.atlas, ATLAS)
        report, links = project(frozen, atlas)
        report.update(frozen_sha256=FROZEN, atlas_sha256=ATLAS, refused=controls(frozen, atlas))
        if args.links:
            report["local_previous"] = links
        print(json.dumps(report, sort_keys=True))
    except (ValueError, OSError, KeyError) as err:
        parser.error(str(err))
