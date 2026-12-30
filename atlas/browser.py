"""Instrument a disposable copy and test rendered controls with hosted Chrome."""
import subprocess,tempfile
from pathlib import Path
src=Path('evidence/Atlas.html').read_text()
check="""<script>
function verify(ok){if(!ok)throw Error('check failed')}
verify(document.querySelector('#detail').textContent.includes('Modeled flux'))
go(D.start)
document.querySelector('#visitor').click()
verify(!document.querySelector('#record').options.length)
go(D.end)
verify(document.querySelector('#record').options.length===D.events.filter(e=>e.type==='DISCOVER').length)
verify(document.querySelector('#copy').textContent.includes('Visitor reading'))
document.querySelector('#author').click()
verify(document.querySelector('#record').options.length===D.records.length)
verify(document.querySelector('#copy').textContent.includes('Inscription'))
verify(document.body.scrollWidth<=innerWidth+2)
for (let key of ['waves','debate','copies','translation','population','knowledge','law','lifecycle','science']){
 document.querySelector('#layer').value=key
 research()
 verify(document.querySelectorAll('#research article').length>1)
}
document.title='ATLAS-PASSED' 
</script>"""
with tempfile.TemporaryDirectory() as tmp:
    page=Path(tmp)/'test.html'
    page.write_text(src+check)
    for width in [390,1300]:
        html=subprocess.check_output(['google-chrome','--headless','--no-sandbox',
            '--disable-gpu','--window-size='+str(width)+',840','--dump-dom',page.as_uri()],
            text=True,timeout=30)
        assert '<title>ATLAS-PASSED</title>' in html, width
        print('BROWSER PASS',width)

