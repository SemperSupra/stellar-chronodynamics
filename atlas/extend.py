"""Run independent evidence layers against one immutable atlas."""
from concurrent.futures import ThreadPoolExecutor
import relief, civic, carriers, population
import science, lifecycle, knowledge, law

def extend(data):
    with ThreadPoolExecutor(max_workers=4) as pool:
        jobs={m.__name__:pool.submit(m.run,data) for m in (science,lifecycle,knowledge,law)}
        evidence={k:v.result() for k,v in jobs.items()}
    data.update(evidence)
    from collections import Counter
    print('SUMMARY',dict(Counter(s['status'] for s in data['science']['stars'].values())),
          data['lifecycle']['counts'],data['law']['counts'],data['knowledge']['blocked_early_reads'])
    with ThreadPoolExecutor(max_workers=5) as pool:
        jobs=dict(population=pool.submit(population.run,data),
                  relief=pool.submit(relief.run,data),
                  unaided=pool.submit(relief.run,data,True,False),
                  readings=pool.submit(carriers.readings,data))
        parts={key:job.result() for key,job in jobs.items()}
    data.update(parts)
    data['civic']=civic.run(data)
    data['copies']=carriers.run(data)
    print('WAVES', data['population']['summary'],data['unaided']['counts'],
          data['relief']['counts'],len(data['civic']),Counter(c['type'] for c in data['copies']),
          sum(r['disputed'] for r in data['readings']))
    return data
