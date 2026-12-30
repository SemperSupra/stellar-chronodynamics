import json
import math
import unittest
from pathlib import Path
if __package__:
    from . import population as p
else:
    import population as p


class Population(unittest.TestCase):
    def test_solar(self):
        for age in [-1,4.58,math.nan]:
            self.assertIsNone(p.solar(age))
        self.assertAlmostEqual(p.solar(0),5/7)
        self.assertAlmostEqual(p.solar(4.57/2),5/6)
        self.assertEqual(p.solar(4.57),1)
        seq=p.control()['samples']
        for left,right in zip(seq,seq[1:]):
            self.assertLess(left['luminosity_solar'],right['luminosity_solar'])
            self.assertAlmostEqual(left['unit_flux_radius_au']**2,left['luminosity_solar'])

    def test_merge(self):
        atlas=json.loads(Path(__file__).with_name('verified32.json').read_text())
        d=p.run(dict(stars=atlas))
        self.assertEqual(d['summary']['r34_hosts'],40)
        self.assertGreater(d['summary']['total_hosts'],32)
        coords={h['id']:h['xyz_ly'] for h in d['hosts']}
        for h in d['hosts']:
            self.assertNotEqual(h['id'],h['nearest_id'])
            self.assertAlmostEqual(h['static_reply_floor_years'],2*math.dist(h['xyz_ly'],coords[h['nearest_id']]))
        with self.assertRaises(ValueError):
            p.archived(b'invalid')
