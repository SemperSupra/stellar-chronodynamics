const vm=require('node:vm');
const [id,route,shock,beds='2']=process.argv.slice(2);
const read=require('./pins19.cjs');
const sites=JSON.parse(read('sites.json')),cases=JSON.parse(read('cases.json'));
if(!Object.hasOwn(sites,id)||!['0','1'].includes(route)||!Object.hasOwn(cases,shock)||!['0','1','2','3'].includes(beds)){
 console.error('Usage: node season16.cjs Niv-3 0 100 [beds 0..3]');process.exit(2)
}
const ctx={};
for(const module of ['resources16','migration16','season16'])vm.runInNewContext(read('workbench/'+module+'.js'),ctx);
console.log(JSON.stringify({model:read('model.txt').trim(),id,route:+route,shock:+shock,beds:+beds,days:ctx.season16(sites[id],+route,cases[shock],+beds)}));
