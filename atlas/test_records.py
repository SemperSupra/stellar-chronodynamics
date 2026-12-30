import json
import unittest

if __package__:
    from .records import make_record, recover
else:
    from records import make_record, recover


class Records(unittest.TestCase):
    def setUp(self):
        self.copy = make_record("cold", "North", -100, "A")

    def test_code_persists_across_sites_but_account_is_local(self):
        other = make_record("cold", "South", 50, "B")
        self.assertEqual(self.copy["law"], other["law"])
        self.assertNotEqual(self.copy["history"], other["history"])
        self.assertEqual(len(set(other["claims"].values())), 3)
        self.assertEqual(len({make_record(k, "X", 0, "C")["code"]
                              for k in ("Vey", "Orra", "Niv")}), 3)

    def test_reading_does_not_change_or_expose_source(self):
        saved = json.dumps(self.copy)
        self.assertEqual(recover(self.copy, "cold", -100)["text"], self.copy["text"])
        foreign = recover(self.copy, "hot", 0)
        self.assertEqual(foreign["status"], "PARTIAL")
        self.assertIn("[…]", foreign["text"])
        for section in self.copy["claims"]:
            self.assertNotIn(self.copy[section], json.dumps(foreign))
        self.assertEqual(json.dumps(self.copy), saved)

    def test_calendar_boundaries(self):
        with self.assertRaises(ValueError):
            recover(self.copy, "cold", -101)
        with self.assertRaises(ValueError):
            recover(self.copy, "cold", True)
        self.assertEqual(recover(self.copy, "cold", 999899)["status"], "READABLE")
        self.assertEqual(recover(self.copy, "cold", 999900)["status"], "FRAGMENTARY")


if __name__ == "__main__":
    unittest.main()

