import unittest, math
from b5_reference import adapt,radii
class TestB5(unittest.TestCase):
    def setUp(self): self.rows=[(0,0,5780),(1,0,5780),(2,0,7500),(3,0,5780)]
    def test_explicit_bounds(self):
        ref=adapt(self.rows,1,2)
        self.assertEqual([x["phase"] for x in ref],["out_of_scope","MS","MS","out_of_scope"])
        self.assertIsNone(ref[2]["radii_au"])
        self.assertIsNone(ref[0]["radii_au"])
    def test_unknown_phase(self):
        for x,y in [(None,2),(1,1),(-1,3),(0,4),(True,2)]:
            with self.assertRaises(ValueError): adapt(self.rows,x,y)
    def test_bad_rows(self):
        for rows in [[(0,0,5780),(0,0,5780)],[(0,0,5780),(math.nan,0,5780)],[(0,0,5780),(1,math.inf,5780)]]:
            with self.assertRaises(ValueError): adapt(rows,0,1)
    def test_solar(self):
        a,b=radii(0,5780)
        self.assertAlmostEqual(a,math.sqrt(1/1.107),places=13)
        self.assertAlmostEqual(b,math.sqrt(1/.356),places=13)
if __name__=="__main__": unittest.main()
