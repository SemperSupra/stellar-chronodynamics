import unittest
if __package__:
    from .dialects import interpret
else:
    from dialects import interpret


class Dialects(unittest.TestCase):
    def test_change(self):
        def at(year):
            return interpret("three vessels", "Vey", "Vey", -100, year)
        self.assertEqual(at(399)["gloss"], "three vessels")
        self.assertEqual(at(400)["gloss"], "three ships")
        self.assertEqual(at(9900)["gloss"], "three urns")
        self.assertEqual(at(9900)["alternative"], "three ships")

    def test_foreign(self):
        r = interpret("[…] signal […]", "Niv", "Orra", 0, 0)
        self.assertEqual(r["gloss"], "[…] message […]")
        self.assertEqual(r["alternative"], "[…] reflection […]")
        self.assertTrue(r["disputed"])
        self.assertFalse(interpret("[…]", "A", "B", 0, 300)["disputed"])

    def test_time(self):
        for when in (-1, True):
            with self.assertRaises(ValueError):
                interpret("bell", "A", "B", 0, when)
