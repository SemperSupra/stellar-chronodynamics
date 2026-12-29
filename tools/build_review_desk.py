"""Embed exact neutral queue into offline HTML, never include user decisions."""
import json,pathlib,sys
inp=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2])
r=json.loads(inp.read_text());assert len(r["candidates"])==8 and not r["decisions"]
data=json.dumps(r,ensure_ascii=True).replace("<","\\u003c").replace(">","\\u003e").replace("&","\\u0026")
template=pathlib.Path("web/review/template.html").read_text();assert template.count("__REVIEW_DATA__")==1
out.write_text(template.replace("__REVIEW_DATA__",data))
