'use strict';
const vm=require('node:vm');
const read=require('./pins19.cjs');
const sites=JSON.parse(read('sites.json')),cases=JSON.parse(read('cases.json')),model=read('model.txt').trim();
const ctx={};
for(const name of ['resources16','migration16','relief17'])vm.runInNewContext(read('workbench/'+name+'.js'),ctx);
try{
 const [id,peer,...nums]=process.argv.slice(2);
 if(nums.length!==5||nums.some(n=>!/^(0|[1-9][0-9]{0,2})$/.test(n)))throw Error();
 const [route,shock,beds,day,extra]=nums.map(Number),query={id,peer,route,shock,beds,day,extra};
 console.log(JSON.stringify({model,query,days:ctx.relief17(sites,cases,query)}));
}catch{
 console.error('Expected two distinct registers, route 0/1, shock 0..100, beds 0..3, effective day 10..69, extra bed 0/1');process.exitCode=2;
}
