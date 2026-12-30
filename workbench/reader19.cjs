const {chromium}=require('playwright'),assert=require('node:assert/strict'),{pathToFileURL}=require('url');
(async()=>{
 const browser=await chromium.launch();
 try{for(const width of [390,1280]){
  const p=await browser.newPage({offline:true,viewport:{width,height:900}}),errors=[];
  p.setDefaultTimeout(5000);
  p.on('pageerror',e=>errors.push(String(e)));
  p.on('request',r=>{if(!r.url().startsWith('file:'))errors.push(r.url())});
  await p.goto(pathToFileURL('out/WorldBuilding-R019-Lore.html').href);
  for(let i=0;i<5;i++){
   await p.locator('nav button').nth(i).click();
   assert.equal(await p.locator('article').count(),[3,2,2,1,1][i]);
   assert(await p.locator('#source').isHidden());
   assert(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
   if(!i)await p.screenshot({path:'out/oral-'+width+'.png',fullPage:true})
  }
  await p.click('#mode');
  assert(await p.locator('#source').isVisible());
  await p.locator('article button').first().click();
  assert.match(await p.textContent('#stage'),/myth/i);
  await p.locator('article button').last().click();
  assert.equal(await p.locator('#ledger details[open]').count(),1);
  assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth),width,"Author evidence must fit viewport");
  await p.locator('#lab summary').click();
  assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth),width,"Transmission controls must fit viewport");
  for(const a of [true,false])for(const b of [true,false]){
   await p.locator('#oral').setChecked(a);await p.locator('#book').setChecked(b);
   assert.equal((await p.textContent('#alternate')).includes('game survives'),a&&b)
  }
  await p.selectOption('#find','ticket');
  assert.match(await p.textContent('#alternate'),/arrivals tray/);
  assert.match(await p.textContent('#alternate'),/no surviving path/);
  await p.click('#resetlab');assert.match(await p.textContent('#alternate'),/game survives/);
  assert.deepEqual(errors,[]);await p.close();console.log('PASS offline lore, all five eras, parent and simulation link',width)
 }}finally{await browser.close()}
})().catch(err=>{console.error(err);process.exit(1)});
