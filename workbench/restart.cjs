const {chromium}=require('playwright'),assert=require('node:assert/strict'),fs=require('fs'),{pathToFileURL}=require('url'),os=require('os'),path=require('path');
(async()=>{
 const dir=fs.mkdtempSync(path.join(os.tmpdir(),'wb14-'));
 try{
 for(const step of ['save','restore','verify removal']){
  const ctx=await chromium.launchPersistentContext(dir,{offline:true,headless:true});
  try {
   const page=await ctx.newPage();page.setDefaultTimeout(5000);
   await page.goto(pathToFileURL('out/WorldBuilding-R017.html').href);
   if(step==='save'){
    await page.selectOption('#a13site','Orra-1');
    await page.selectOption('#route','1');await page.locator('#damage').fill('40');await page.locator('#days button').last().click();
    await page.fill('#reason','Synthetic restart probe');await page.click('#save');await page.click('#keep');
    assert.match(await page.textContent('#msg'),/Saved on/);
   }else{
    await page.click('#restoreNotes');
    if(step==='restore'){
     await page.locator('#notes button').click();
     assert.equal(await page.inputValue('#a13site'),'Orra-1');
     assert.equal(await page.inputValue('#damage'),'40');
     assert.equal(await page.inputValue('#route'),'1');assert.match(await page.textContent('#delta'),/Day 14/);
     page.once('dialog',d=>d.accept());await page.click('#forget');
     assert.match(await page.textContent('#msg'),/removed/);
    }else assert.equal(await page.locator('#notes li').count(),0);
   }
  }finally{await ctx.close()}
 }
 console.log('PASS fresh Chromium processes save, recover register/day/shock and forget')
 }finally{fs.rmSync(dir,{recursive:true,force:true})}
})().catch(err=>{console.error(err);process.exit(1)});
