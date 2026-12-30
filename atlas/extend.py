"""Run independent evidence layers against one immutable atlas."""
from concurrent.futures import ThreadPoolExecutor
import science, lifecycle, knowledge, law

def extend(data):
    with ThreadPoolExecutor(max_workers=4) as pool:
        jobs={m.__name__:pool.submit(m.run,data) for m in (science,lifecycle,knowledge,law)}
        evidence={k:v.result() for k,v in jobs.items()}
    data.update(evidence)
    from collections import Counter
    print('SUMMARY',dict(Counter(s['status'] for s in data['science']['stars'].values())),
          data['lifecycle']['counts'],data['law']['counts'],data['knowledge']['blocked_early_reads'])
    return data
