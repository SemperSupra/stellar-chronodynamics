import json
import unittest

if __package__:
    from .lifecycle import run, trajectory
else:
    from lifecycle import run, trajectory


class Lifecycle(unittest.TestCase):
    def trace(self, rates):
        return trajectory("S", "Cold", enumerate(rates, 1))

    def test_foundation_accounting(self):
        # 25 gross - 5 costs produces 20 per step. No origin before step five.
        s, e = self.trace([25] * 4)
        self.assertEqual((s["reserve"], e), (80, []))
        s, e = self.trace([25] * 6)
        self.assertEqual([(v["year"],v["type"]) for v in e], [(5,"EMERGE")])
        self.assertEqual((s["reserve"], s["scale"]), (99,3))
        self.assertEqual(self.trace([5]*200)[0]["state"], "LATENT")

    def test_recovery_or_absorbing_extinction(self):
        # Identical histories up to first decline. Only future renewal changes.
        history = [10] * 31
        s, e = self.trace(history)
        self.assertEqual((e[-1]["type"], s["reserve"], s["scale"]), ("DECLINE",40,6))
        recovered, a = self.trace(history + [30]*30)
        ended, b = self.trace(history + [0]*10 + [30]*20)
        self.assertEqual(a[:2], b[:2])
        self.assertEqual((a[-1]["type"], recovered["state"]), ("RECOVER","ACTIVE"))
        self.assertEqual((b[-1]["year"], b[-1]["type"], ended["scale"]), (38,"EXTINCT",0))

    def test_no_authored_dates_or_order_dependency(self):
        x = dict(id="x", lum=1, orbit=1, age=2)
        d = dict(start=-100000, end=100000, stars=[x, dict(id="y")])
        a = run(d)
        self.assertEqual(a, run(dict(d, stars=list(reversed(d["stars"])),
                                    events=[dict(type="END", year=0)])))
        self.assertEqual(a["sites"][1]["state"], "UNKNOWN")
        self.assertEqual(a["counts"]["EMERGE"], 1)
        json.dumps(a, allow_nan=False)
        with self.assertRaises(ValueError):
            run(dict(d, stars=[x,x]))
