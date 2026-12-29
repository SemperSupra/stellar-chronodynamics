// Test only: scripted dispositions, never attributed to a human.
const {chromium}=require('playwright');const fs=require('node:fs');const path=require('node:path');
(async()=>{const browser=await chromium.launch({headless:true});try{
 const page=await browser.newPage({viewport:{width:390,height:844},acceptDownloads:true});const errors=[];page.on('pageerror',e=>errors.push(String(e)));
 await page.goto('file://'+path.resolve(process.argv[2]));
 if(await page.locator('#count').textContent()!=='8 pending · 0 decided')throw Error('initial');
 await page.locator('#accept').click();if(!(await page.locator('#status').textContent()).includes('Supply'))throw Error('missing provenance accepted');
 await page.locator('#actor').fill('synthetic-browser-operator');await page.locator('#reason').fill('scripted validation');
 await page.locator('#accept').click();
 await page.locator('[data-id="10-1"]').click();await page.locator('#wording').fill('Edited fictional wording not semantically validated');
 await page.locator('#edit').click();await page.locator('#accept').click();
 await page.locator('[data-id="11-0"]').click();await page.locator('#reject').click();
 await page.locator('#priority').fill('DAMAGE_SHOCK');await page.locator('#prefs').click();
 if(await page.locator('#count').textContent()!=='5 pending · 3 decided'||errors.length)throw Error('decision state/page errors');
 const d=page.waitForEvent('download');await page.locator('#export').click();const dl=await d;await dl.saveAs(process.argv[3]);
 const obj=JSON.parse(fs.readFileSync(process.argv[3]));if(obj.decisions.length!==4||obj.decisions[2].expected_revision!==1||obj.preferences.priority_kinds[0]!=='DAMAGE_SHOCK')throw Error('export');
 await page.screenshot({path:process.argv[4],fullPage:true});
 console.log('PASS real Chromium: empty provenance refusal, accept, edit+accept, reject, preference, download, mobile viewport; 4 scripted decisions');
 }finally{await browser.close()}})().catch(e=>{console.error(e);process.exit(1)});
