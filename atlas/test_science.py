import json
import math
import unittest
if __package__:
    from . import science as s
else:
    import science as s


class Reference(unittest.TestCase):
    def setUp(self):
        self.body = dict(id='test', planet='test b', orbit=1., mass=1.,
                         period_days=365.2569, eccentricity=.1, lum=1.)

    def test_domain(self):
        for age in (5.69,5.72,math.nan):
            self.assertIsNone(s.reference(age))
        self.assertAlmostEqual(math.log10(s.reference(5.696397)['luminosity_solar']),.5055)
        self.assertEqual(s.reference(5.693063)['mode'],'KNOT')
        self.assertEqual(s.reference(5.699731)['phase'],'UNKNOWN')

    def test_orbit(self):
        a = s.assess(self.body)
        self.assertEqual(a['status'],'CONDITIONAL')
        self.assertLess(a['period_residual'],1e-6)
        p = a['orbit_samples']
        self.assertAlmostEqual(p[0]['radius_au'],.9)
        self.assertAlmostEqual(p[4]['radius_au'],1.1)
        self.assertAlmostEqual(p[0]['flux_earth']/p[4]['flux_earth'],(11/9)**2)
        self.assertAlmostEqual(p[-1]['flux_earth'],p[0]['flux_earth'])
        for i,row in enumerate(p):
            theta = math.radians(row['true_anomaly_deg'])
            E = 2*math.atan2(math.sqrt(.9)*math.sin(theta/2),math.sqrt(1.1)*math.cos(theta/2))
            self.assertAlmostEqual(math.sin(E-.1*math.sin(E)),math.sin(i*math.tau/8))
            self.assertAlmostEqual(row['radius_au'],.99/(1+.1*math.cos(theta)))

    def test_unknown(self):
        for e in (None,1.,-1.,math.nan):
            self.assertEqual(s.assess(dict(self.body,eccentricity=e))['status'],'UNKNOWN')
        self.assertEqual(s.assess(dict(self.body,period_days=200))['status'],'HOLD')
        self.assertEqual(s.assess(dict(self.body,eccentricity=0))['status'],'CONDITIONAL')

    def test_reference_separation(self):
        d=s.run(dict(stars=[self.body]))
        json.dumps(d,allow_nan=False)
        self.assertEqual(d['stars']['test']['stellar_track'],'UNMATCHED')
        self.assertEqual(len(d['reference']['samples']),7)
        self.assertGreater(d['reference']['samples'][0]['reference_orbit'][0]['flux_earth'],
                           d['reference']['samples'][-1]['reference_orbit'][0]['flux_earth'])
