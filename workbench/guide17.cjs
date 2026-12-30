const {chromium}=require('playwright'),assert=require('node:assert/strict'),fs=require('fs'),{pathToFileURL}=require('url'),os=require('os'),path=require('path');
(async()=>{
 const dir=fs.mkdtempSync(path.join(os.tmpdir(),'wb17-')),errors=[];
 const url=pathToFileURL('out/WorldBuilding-R018.html').href;
 const cli=extra=>JSON.parse(require('child_process').execFileSync(process.execPath,['tools/welfare18.cjs','Niv-3','Niv-2','0','100','1','19',extra]));
 try{
 for(const step of [0,1,2]){
  const ctx=await chromium.launchPersistentContext(dir,{offline:true,viewport:{width:step===1?390:1280,height:910}});
  try{
   const p=await ctx.newPage();p.setDefaultTimeout(7500);p.on('pageerror',e=>errors.push(String(e)));
   await p.goto(url);
   async function save(button,file){
    const pending=p.waitForEvent('download');await p.click('#'+button);
    await (await pending).saveAs('out/'+file+'.json');
    return JSON.parse(fs.readFileSync('out/'+file+'.json'))
   }
   if(!step){
    await p.selectOption('#a13site','Niv-3');await p.selectOption('#route','0');
    await p.locator('#damage').fill('100');await p.selectOption('#peer17','Niv-2');
    await p.selectOption('#day17','19');await p.fill('#why17','Test replenishment ก <em>reason</em>');
    for(const action of ['bed','power','water']){
     await p.selectOption('#aid18',action);await p.click('#preview17');
     assert.deepEqual(await save('json17',action),cli(action))
    }
    await p.locator('#seek17').fill('20');
    assert.match(await p.textContent('#cargo18'),/Delivered 24 L/);
    await p.click('#save17');await p.waitForFunction(()=>document.querySelector('#status17').textContent.includes('Saved'));
    await p.click('#original17');await p.click('#apply17');await p.waitForFunction(()=>document.querySelector('#status17').textContent.includes('Preview'));assert.match(await p.textContent('#status17'),/Preview/);
    await p.click('#preview17');await p.selectOption('#day17','20');await p.click('#apply17');await p.waitForFunction(()=>document.querySelector('#status17').textContent.includes('Recall'));
    assert.match(await p.textContent('#status17'),/Recall/);
    await p.click('#recall17');await p.click('#apply17');await p.waitForFunction(()=>document.querySelector('#now17').textContent.includes('Applied'));assert.match(await p.textContent('#now17'),/Applied/);
    await save('export17','proposal');await p.locator('#relief').screenshot({path:'out/guide-wide.png'});
   }else{
    await p.click('#recall17');assert.equal(await p.inputValue('#day17'),'19');
    assert.equal(await p.locator('#audit17 em').count(),0);
    if(step===1){
     assert.match(await p.textContent('#now17'),/Applied/);
     assert.deepEqual(await save('json17','relief'),cli('water'));
     await p.locator('#relief').screenshot({path:'out/guide-mobile.png'});
     await p.click('#undo17');await p.waitForFunction(()=>document.querySelector('#status17').textContent.includes('reversed'));assert.match(await p.textContent('#status17'),/reversed/);
    }else{
     assert.deepEqual(await save('json17','reversed'),cli('none'));
     const x=JSON.parse(fs.readFileSync('out/proposal.json'));x.model='0'.repeat(64);
     await p.setInputFiles('#file17',{name:'old.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(x))});
     await p.waitForFunction(()=>document.querySelector('#status17').textContent.includes('stale'));
     await p.setInputFiles('#file17','out/proposal.json');
     await p.waitForFunction(()=>document.querySelector('#status17').textContent.includes('Imported'));
     assert.match(await p.textContent('#now17'),/Preview/);assert.equal(await p.locator('#audit17 li').count(),3)
    }
   }
   assert.deepEqual(errors,[]);
  }finally{await ctx.close()}
 }
 console.log('PASS proposal, visible scope, restart, applied CLI parity, reversal, second restart, stale refusal and preview import')
 }finally{fs.rmSync(dir,{recursive:true,force:true})}
})().catch(e=>{console.error(e);process.exit(1)});
