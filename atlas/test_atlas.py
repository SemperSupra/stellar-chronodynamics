import unittest
import build

class Atlas(unittest.TestCase):
    def test_motion(self):
        a=dict(x=0,y=0,z=0,vx=0,vy=0,vz=0,lum=1,orbit=1)
        self.assertEqual(build.intercept(a,dict(a,x=10,vx=.01),0,.02),1000)
        self.assertEqual(build.intercept(a,dict(a,x=10,vx=-.01),0,.04),200)
        self.assertGreater(build.flux(a,1000),build.flux(a,-1000))

    def test_sources(self):
        stars=[dict(id=str(i),x=i,y=0,z=0,vx=0,vy=0,vz=0,lum=1,orbit=1+i) for i in range(9)]
        d=build.simulate(stars)
        self.assertEqual(d,build.simulate(stars))
        prior={}
        for e in d['events']:
            if 'source' in e:
                self.assertIn(e['source'],prior)
            if e['type']=='DISCOVER':
                original=prior[e['source']]
                self.assertEqual(e['site'],original['site'])
                self.assertLessEqual(build.CULTURES[original['civ']][1],e['year'])
            prior[e['id']]=e
        self.assertTrue(any(r['references'] for r in d['records']))
        for r in d['records']:
            self.assertEqual(prior[r['write_event']]['copy_sha256'],build.seal(r['text']))
            for ref in r['references']:
                self.assertEqual(prior[ref]['type'],'DISCOVER')

