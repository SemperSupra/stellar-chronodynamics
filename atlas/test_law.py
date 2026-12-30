import unittest, build, law

class Laws(unittest.TestCase):
    def test_history(self):
        data=build.simulate([dict(id=str(i),x=i,y=0,z=0,vx=0,vy=0,vz=0,lum=1,orbit=1+i) for i in range(9)])
        rows=law.run(data)['entries']
        first=next(e for e in rows if e['act']=='ENACT')
        y=first['year']
        at=lambda t:law.as_of(rows,first['scope'],t)
        self.assertNotIn('seal',at(y-1))
        self.assertEqual(at(y)['seal'],at(y+1)['seal'])
        self.assertIn('Two independent',at(y+2)['seal'])
        self.assertEqual(set(at(y+11)),{'charter'})
        first['text']='edited'
        with self.assertRaises(ValueError): law.validate(rows)
