import unittest, json
from pathlib import Path
import build, extend

class Coupling(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.d=extend.extend(build.simulate(json.loads(Path(__file__).with_name('expanded32.json').read_text())))

    def test_control(self):
        self.assertNotIn('RELIEF',self.d['unaided']['counts'])
        for key in ['unaided','relief']:
            x=self.d[key]
            self.assertEqual(x['received']+x['lost'],x['shipped'])
            self.assertGreater(x['counts']['EXPANSION'],0)

    def test_causality(self):
        causes={x['id']:x for x in self.d['relief']['events']}
        docs={x['id']:x for x in self.d['civic']+self.d['law']['entries']}
        for act in self.d['civic']:
            self.assertEqual(causes[act['cause']]['site'],act['site'])
        self.assertEqual({'SIGNAL','TABLET'},{x['type'] for x in self.d['copies']})
        for item in self.d['copies']:
            doc=docs[item['root']]
            self.assertLessEqual(doc['year'],item['depart'])
            self.assertLess(item['depart'],item['year'])
            self.assertEqual((item['source'],item['text']),(doc['site'],doc['text']))

    def test_translation(self):
        for item in self.d['readings']:
            for key in ('gloss','alternative'):
                self.assertEqual(item[key].count('[…]'),item['visible'].count('[…]'))
