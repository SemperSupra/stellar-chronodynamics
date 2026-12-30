const {chromium}=require('playwright'),assert=require('node:assert/strict'),fs=require('fs'),{pathToFileURL}=require('url');
(async()=>{
 const browser=await chromium.launch();
 try{
  const c=await browser.newContext({offline:true});
  const pages=await Promise.all(['water','power'].map(async action=>{
   const p=await c.newPage();p.setDefaultTimeout(7500);
   await p.goto(pathToFileURL('out/WorldBuilding-R018.html').href);
   await p.selectOption('#aid18',action);await p.fill('#why17','Synthetic operator '+action);await p.click('#preview17');return p
  }));
  async function race(button){
   await Promise.all(pages.map(p=>p.evaluate(id=>document.getElementById(id).click(),button)));
   await Promise.all(pages.map(p=>p.waitForFunction(()=>/Saved|Storage unavailable or changed/.test(document.querySelector('#status17').textContent))));
   const status=await Promise.all(pages.map(p=>p.textContent('#status17')));
   assert.equal(status.filter(s=>s.startsWith('Saved')).length,1);
   assert.equal(status.filter(s=>s.includes('changed')).length,1);return status
  }
  const save=await race('save17');
  for(const p of pages){await p.reload();await p.click('#recall17')}
  const apply=await race('apply17');
  const log=await pages[0].evaluate(()=>JSON.parse(localStorage.getItem('wb18:'+wb.model)));
  assert.deepEqual(log.map(x=>x.action),['proposal','applied']);assert.deepEqual(log[0].query,log[1].query);
  fs.writeFileSync('out/race.json',JSON.stringify({save,apply,log},null,2));
  console.log('PASS competing tabs, one proposal and one application, two stale writers rejected')
 }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exit(1)});
