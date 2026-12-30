"""Feed atlas inscriptions and *only* their encountered glosses into native R31.

Use the World Systems checkout in world/ (or set R31_DIR to its r31 directory).
R31 archive storage uses zero for a missing transmission time. Use positive
'at' ticks, leaving signed 'year' and the original sealed ledger intact.
"""
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import sys

PIN = "fcf7a0cf6b7bc263fbee812d672b87e3fc5c244f"


def native():
    root = Path(os.environ.get("R31_DIR", "world/rdte/world-systems/r31"))
    key = "_atlas_world_systems_r31"
    if key not in sys.modules:
        spec = importlib.util.spec_from_file_location(key, root/"knowledge.py")
        module = importlib.util.module_from_spec(spec)
        sys.modules[key] = module
        try:
            spec.loader.exec_module(module)
        except Exception:
            del sys.modules[key]
            raise
    return sys.modules[key]


def seal(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True).encode()).hexdigest()


def require(ok, message):
    if not ok:
        raise ValueError(message)


def run(data):
    engine = native()
    events = data["events"]
    require(seal(events) == data["ledger_sha256"], "atlas digest mismatch")
    offset = 1 - data["start"]
    ledger = engine.ImmutableLedger({"events": [
        dict(e, at=e["year"]+offset) for e in events
    ]})
    store = engine.KnowledgeStore(ledger)
    records = {r["id"]: r for r in data["records"]}
    require(len(records) == len(data["records"]), "duplicate record")
    prior = {}
    written = {}
    previous = data["start"]
    evidence = []
    for i, e in enumerate(events):
        year, eid, kind = e["year"], e["id"], e["type"]
        require(type(year) is int and previous <= year <= data["end"], "event chronology")
        require(eid not in prior and seal({k:v for k,v in e.items() if k != "id"}) == eid,
                "invalid or repeated event id")
        previous = year
        if kind in ("WRITE", "DISCOVER"):
            rid = e["record_id"]
            site, polity = e["site"], e["civ"]
            r = records[rid]
            source = prior.get(e["source"])
            require(source is not None and r["site"] == source["site"] == site, "nonlocal source")
            if kind == "WRITE":
                require(rid not in written and r["write_event"] == eid and year == r["year"]
                        and polity == r["civ"] == source["civ"]
                        and source["type"] in ("ORIGIN", "SETTLE")
                        and source["id"] == r["source_event"]
                        and seal(r["text"]) == r["copy_sha256"] == e["copy_sha256"],
                        "invalid inscription provenance")
                written[rid] = eid
                # A deposit is witnessed. Its account or law need not be true.
                claim = {"deposited":rid, "copy_sha256":r["copy_sha256"]}
                status = "direct-witness"
            else:
                require(written.get(rid) == e["source"] and source["type"] == "WRITE",
                        "discovery without a prior deposit")
                claim = {"gloss":e["text"], "status":e["status"]}
                status = "inferred"
            tick = year + offset
            observer = polity+"@"+site
            obs = store.observe(observer, i, tick)
            assertion = store.record_assertion(
                eid, observer, i, tick, claim, observation_time=obs.observation_time,
                epistemic_status=status, root_assertion_id=written[rid])
            # One archive per entry permits time-sliced retrieval without
            # treating a later arrival as already present in an older view.
            store.create_archive(eid, polity, "restricted")
            store.store_in_archive(eid, eid, tick)
            require(store.retrieve(eid, polity, tick) == [assertion], "archive round trip")
            try:
                store.retrieve(eid, polity, tick-1)
            except engine.CausalOrderError:
                pass
            else:
                raise ValueError("premature reading")
            evidence.append(dict(year=year, observer=observer, event_id=eid, record_id=rid,
                                 status=status, root=assertion.root_assertion_id, claim=claim))
        prior[eid] = e
    require(len(written) == len(records), "orphan record")
    roots = store.independent_witness_count(list(store.assertions.values()))
    require(roots == len(written), "derivative gloss counted as independent document")
    require(ledger.digest == engine.sha256_obj({"events":list(ledger.events)})
            and seal(events) == data["ledger_sha256"], "ledger changed")
    return dict(engine="World Systems R31", revision=PIN, at_offset=offset,
                atlas_sha256=data["ledger_sha256"], r31_sha256=ledger.digest,
                deposits=len(written), readings=len(evidence)-len(written),
                document_roots=roots, blocked_early_reads=len(evidence), entries=evidence)
