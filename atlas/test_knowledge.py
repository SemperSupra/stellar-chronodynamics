import unittest
if __package__:
    from . import knowledge as k
else:
    import knowledge as k


def fixture():
    events = []
    def add(year, kind, civ="A", **kwargs):
        e = dict(year=year, type=kind, civ=civ, site="X", **kwargs)
        e["id"] = k.seal(e)
        events.append(e)
        return e["id"]
    root = add(-20,"ORIGIN")
    digest = k.seal("unpublished in visitor view")
    deposit = add(-19,"WRITE",source=root,record_id="I",copy_sha256=digest)
    record = dict(id="I",site="X",civ="A",year=-19,text="unpublished in visitor view",
                  copy_sha256=digest,write_event=deposit,source_event=root)
    for year, visitor in [(-2,"B"),(10,"C")]:
        add(year,"DISCOVER",visitor,source=deposit,record_id="I",text="fragment",status="PARTIAL")
    return dict(start=-20,end=20,events=events,records=[record],ledger_sha256=k.seal(events))


class Knowledge(unittest.TestCase):
    def test_native_signed_year_and_lineage(self):
        data = fixture()
        output = k.run(data)
        self.assertEqual(output,k.run(data))
        self.assertEqual((output["readings"],output["document_roots"],output["blocked_early_reads"]),(2,1,3))
        self.assertEqual(output["entries"][1]["claim"],{"gloss":"fragment","status":"PARTIAL"})
        self.assertEqual(output["entries"][1]["year"],-2)

    def test_invalid_claims(self):
        data = fixture()
        data["records"][0]["text"]="forged"
        with self.assertRaisesRegex(ValueError,"inscription"):
            k.run(data)
        data = fixture()
        e = data["events"][-1]
        del e["id"]
        e["site"]="elsewhere"
        e["id"]=k.seal(e)
        data["ledger_sha256"]=k.seal(data["events"])
        with self.assertRaisesRegex(ValueError,"nonlocal"):
            k.run(data)

    def test_restricted(self):
        m=k.native()
        store=m.KnowledgeStore(m.ImmutableLedger({"events":[]}))
        store.create_archive("private","A","restricted")
        with self.assertRaises(m.AccessDeniedError):
            store.retrieve("private","B",10)
