'use strict';
// Byte identity of the frozen R018 experiment. Never infer a new revision from an edited input.
const fs=require('node:fs'),path=require('node:path'),{createHash}=require('node:crypto');
const pins={
  "cases.json": "c47f540c6759d3d34aa23a7857b81c1ac6892a9b4c61e5f68591edccc020727e",
  "sites.json": "3f7c20554298e2b8f18b96fd8784ae8ae62cb2d7d1c8473e7092837f7628f4a8",
  "model.txt": "777e89048d6ff2a288044de413a6568db54f81f8acd7b930d634f4f8fbea6c94",
  "workbench/migration16.js": "10d26e8548949e92eee0d4bc9e85801f7854c5a34f8ffd4500c831d64ee89625",
  "workbench/relief17.js": "e33297112ea9353bcf5e66229bd34eeb692637b8b565a11714f7ea14299eb5ad",
  "workbench/relief18.js": "4a60c33a53b0bf8610c6395bdfd9d5a228a0b2bbe391d5fd8da33f707118792c",
  "workbench/resources16.js": "2eb963464e09473cfe975c4f042155487e694302ca4b58a3ed11356d86732bce",
  "workbench/season16.js": "b55322918d2dea3e8b87c3e33581d18260f8653467808a36117156b561550e6a",
  "workbench/welfare18.js": "d160b467675cda27b229056eaab88a626f8e3dbe32767a462154e0431a576c05"
};
const installed=['model.txt','sites.json','SHA256SUMS'].some(f=>fs.existsSync(path.join(__dirname,'..',f)));
const root=installed?path.join(__dirname,'..'):path.resolve('out');
module.exports=function read(name){
 const data=fs.readFileSync(path.join(name.startsWith('workbench/')?path.join(__dirname,'..'):root,name));
 if(createHash('sha256').update(data).digest('hex')!==pins[name])throw Error('Frozen R018 input mismatch: '+name);
 return data.toString('utf8');
};
