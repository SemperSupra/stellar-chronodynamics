import unittest
import copy
import lifecycle
import relief
import build


def sample():
    stars=[dict(id=str(i),x=i*8,y=0,z=0,vx=.0001*i,vy=0,vz=0,
                orbit=1,lum=flux,age=4) for i,flux in enumerate((1,1,1,12,100,300))]
    data=dict(stars=stars,start=-100000,end=100000)
    data['lifecycle']=lifecycle.run(data)
    return data


class Relief(unittest.TestCase):
    def test_isolated_oracle(self):
        d=sample()
        expected=[(e['year'],e['site'],e['type'].replace('DECLINE','SHORTAGE'))
                  for e in d['lifecycle']['events']]
        result=relief.run(d,trade=False)
        self.assertEqual(expected,[(e['year'],e['site'],e['type']) for e in result['events']])
        self.assertEqual(result['shipped'],0)

    def test_causal_arrival(self):
        d=sample()
        saved=copy.deepcopy(d)
        result=relief.run(d)
        self.assertEqual(saved,d)
        self.assertEqual(result,relief.run(d))
        self.assertGreater(result['counts'].get('EXPANSION',0),0)
        self.assertGreater(result['counts'].get('RELIEF',0),0)
        shipped=received=0
        for e in result['events']:
            if 'depart' not in e: continue
            src,dst=(d['stars'][int(e[k])] for k in ('source','site'))
            if e['request'] is not None:
                self.assertLessEqual(build.intercept(dst,src,e['request'],1),e['depart'])
            self.assertEqual(build.intercept(src,dst,e['depart'],.02),e['year'])
            self.assertGreaterEqual(e['source_after'],40)
            shipped+=e['units']
            received+=e['credited']
        self.assertEqual((shipped,received,shipped-received),
                         (result['shipped'],result['received'],result['lost']))
