const {chromium}=require('playwright'),assert=require('node:assert/strict'),fs=require('fs'),{pathToFileURL}=require('url');
(async()=>{
 const browser=await chromium.launch();
 try{for(const width of [390,1280]){
  const p=await browser.newPage({offline:true,viewport:{width,height:900}}),errors=[];
  p.setDefaultTimeout(5000);
  p.on('pageerror',e=>errors.push(String(e)));p.on('request',r=>{if(!r.url().startsWith('file:'))errors.push(r.url())});
  await p.goto(pathToFileURL('out/WorldBuilding-R018.html').href);
  await p.locator('#a13chart').evaluate(async c=>{
   const frame=()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)));
   c.style.width='32px';await frame();
   c.style.removeProperty('width');await frame();
  });
  assert.deepEqual(errors,[]);
  const ids=await p.locator('#a13site option').evaluateAll(a=>a.map(x=>x.value));
  assert.equal(ids.length,34);
  const first=await p.inputValue('#a13site');
  await p.screenshot({path:'out/width-'+width+'.png',fullPage:true});
  assert(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
  await p.selectOption('#a13site','Niv-2');
  await p.selectOption('#route','0');await p.selectOption('#beds','3');
  await p.locator('#cursor').fill('19');
  assert.match(await p.textContent('#host16'),/2 of 3 beds/);
  assert.match(await p.textContent('#move16'),/refused.*unmet demand/);
  await p.locator('#colony').screenshot({path:'out/dry-host-'+width+'.png'});
  await p.selectOption('#a13site','Niv-3');
  await p.locator('#damage').fill('100');await p.selectOption('#route','0');
  assert.equal(await p.inputValue('#route'),'0');
  await p.locator('#cursor').fill('23');
  assert.match(await p.textContent('#move16'),/refused/);
  assert.match(await p.textContent('#host16'),/0 L/);
  const waitSeason=p.waitForEvent('download');await p.click('#download16');
  const actual=JSON.parse(fs.readFileSync(await (await waitSeason).path()));
  const expected=JSON.parse(require('node:child_process').execFileSync(process.execPath,['tools/season16.cjs','Niv-3','0','100']));
  assert.deepEqual(actual,expected);
  fs.writeFileSync('out/season.json',JSON.stringify(actual));
  await p.locator('#cursor').fill('28');
  assert.match(await p.textContent('#res16'),/4 home/);
  await p.selectOption('#beds','0');await p.locator('#cursor').fill('21');
  assert.match(await p.textContent('#res16'),/4 home/);
  await p.selectOption('#beds','2');await p.locator('#cursor').fill('23');
  await p.selectOption('#route','1');assert.equal(await p.inputValue('#route'),'1');
  await p.locator('#days button').last().click();assert(Number(await p.textContent('#count-colony'))<4);
  const population=async()=>Promise.all(['colony','transit','refuge'].map(async k=>Number(await p.textContent('#count-'+k))));
  assert.equal((await population()).reduce((a,b)=>a+b),4);
  await p.screenshot({path:'out/impact-'+width+'.png',fullPage:true});
  await p.locator('#damage').fill('0');assert.equal(await p.textContent('#count-colony'),'4');
  await p.selectOption('#a13site',first);
  await p.selectOption('#route','1');await p.locator('#damage').fill('80');
  await p.locator('#days button').last().click();assert.match(await p.textContent('#delta'),/20 damage/);
  await p.fill('#reason','ก fictional <em>note</em>');await p.click('#save');await p.click('#save');
  assert.equal(await p.locator('#notes li').count(),1);
  await p.click('#keep');assert.match(await p.textContent('#msg'),/Saved on/);
  const pending=p.waitForEvent('download');await p.click('#export');const file=await (await pending).path();
  fs.copyFileSync(file,'out/synthetic-export.json');
  const data=JSON.parse(fs.readFileSync(file));assert.equal(data.notes[0].id,first);assert.equal(data.notes[0].route,1);assert.equal(data.model,fs.readFileSync('out/model.txt','utf8').trim());
  for(const id of ids){
   await p.selectOption('#a13site',id);
   assert.equal(await p.inputValue('#damage'),id===first?'80':'60');
   assert(await p.evaluate(id=>document.querySelector('#trace').textContent.includes(atlas.records.find(r=>r.id===id).source_event),id))
  }
  await p.locator('#a13time').fill('-100000');assert(await p.isHidden('#active'));
  await p.reload();await p.click('#restoreNotes');await p.locator('#notes button').click();
  assert.equal(await p.inputValue('#damage'),'80');
  await p.reload();await p.setInputFiles('#upload',file);
  await p.waitForSelector('#notes li');assert.equal(await p.locator('#notes em').count(),0);
  data.model='0'.repeat(64);
  await p.setInputFiles('#upload',{name:'bad.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(data))});
  await p.waitForFunction(()=>document.querySelector('#msg').textContent.includes('unchanged'));
  assert.equal(await p.locator('#notes li').count(),1);
  assert.deepEqual(errors,[]);console.log('PASS offline',width,'all 34 settlements, scoped preview, notes round-trip, stale refusal');await p.close();
 }}finally{await browser.close()}
})().catch(e=>{console.error(e);process.exit(1)});
