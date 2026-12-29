const {chromium}=require('playwright');
const fs=require('node:fs'),path=require('node:path'),assert=require('node:assert/strict');
const {pathToFileURL}=require('node:url');
const file=name=>path.resolve(process.argv[2],name);
const preview=JSON.parse(fs.readFileSync(file('preview.json')));
(async()=>{
 const browser=await chromium.launch({headless:true});
 try {
  const page=await browser.newPage({offline:true,viewport:{width:390,height:844}});
  const errors=[];
  page.on('pageerror',err=>errors.push(String(err)));
  page.on('request',req=>{if(!req.url().startsWith('file:'))errors.push(req.url())});
  await page.goto(pathToFileURL(file('studio.html')).href);
  const state=()=>page.evaluate(()=>['review-data','log','count','snapshot'].map(id=>document.getElementById(id).textContent));
  const original=await state();
  assert.equal(original[2],'8 pending · 0 decided');
  assert(await page.isHidden('#difference'));
  await page.focus('#compare');await page.keyboard.press('Enter');
  assert(await page.isVisible('#difference'));
  assert.deepEqual(await page.locator('#difference code').allTextContents(),
   preview.changes.flatMap(c=>[c.before_id,c.after_id].filter(Boolean)));
  assert.deepEqual(await state(),original);
  assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
  await page.locator('#comparison').screenshot({path:file('preview.png')});
  await page.keyboard.press('Tab');await page.keyboard.press('Enter');
  assert(await page.isHidden('#difference'));
  assert(await page.locator('#compare').evaluate(e=>e===document.activeElement));
  assert.deepEqual(await state(),original);assert.deepEqual(errors,[]);
  console.log('PASS offline comparison, witness IDs, keyboard restore and neutral queue');
 } finally {await browser.close()}
})().catch(err=>{console.error(err);process.exit(1)});
