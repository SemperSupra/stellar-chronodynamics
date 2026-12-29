const {chromium}=require('playwright');
const fs=require('node:fs'),path=require('node:path'),assert=require('node:assert/strict');
const {pathToFileURL}=require('node:url');
const file=name=>path.resolve(process.argv[2],name);
const info=JSON.parse(fs.readFileSync(file('inspect.json')));
(async()=>{
 const browser=await chromium.launch({headless:true});
 try{
  for(const [width,height] of [[390,844],[1280,800]]){
   const page=await browser.newPage({viewport:{width,height},offline:true});
   const errors=[];
   page.on('pageerror',err=>errors.push(String(err)));
   page.on('request',req=>{if(!req.url().startsWith('file:'))errors.push(req.url())});
   await page.goto(pathToFileURL(file('studio.html')).href);
   const days=page.locator('#lanes button'),ids=[];
   await page.keyboard.press('Tab');await page.keyboard.press('Tab');
   assert(await days.first().evaluate(b=>b===document.activeElement));
   for(let i=0;i<await days.count();i++){
    await page.keyboard.press('Enter');
    assert.equal(await days.nth(i).getAttribute('aria-pressed'),'true');
    ids.push(...await page.locator('#events code').allTextContents());
    await page.keyboard.press('Tab');
   }
   assert.deepEqual(ids,info.evidence_ids);
   assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
   await page.reload();
   await page.locator('#events button').first().click();
   assert(await page.locator('#actor').evaluate(b=>b===document.activeElement));
   await page.evaluate(()=>window.scrollTo(0,0));
   await page.screenshot({path:file('studio-'+width+'.png'),fullPage:true});
   const receipt={width,height,ids,errors,title:await page.textContent('#title')};
   fs.writeFileSync(file('studio-'+width+'.json'),JSON.stringify(receipt));
   assert.deepEqual(errors,[]);await page.close();
  }
 }finally{await browser.close()}
})().catch(err=>{console.error(err);process.exit(1)});
