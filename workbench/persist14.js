const key='wb15:'+wb.model+':'+atlas.ledger_sha256+':'+source;
function envelope(){return {schema:'wb15',model:wb.model,ledger:atlas.ledger_sha256,source,notes}}
$('keep').onclick=()=>{
 try{
  const prev=localStorage.getItem(key);
  if(prev!==null)mergeNotes(JSON.parse(prev));
  if(!notes.length)throw Error();
  const raw=JSON.stringify(envelope());
  if(new Blob([raw]).size>524288)throw Error();
  localStorage.setItem(key,raw);
  if(localStorage.getItem(key)!==raw)throw Error();
  put('msg','Saved on this browser. Export a copy before moving the file.');
 }catch{put('msg','Could not save. Check notes or export JSON instead.')}
};
$('restoreNotes').onclick=()=>{try{
 const raw=localStorage.getItem(key);if(!raw)throw Error();
 mergeNotes(JSON.parse(raw));put('msg','Saved proposals restored for review.');
}catch{put('msg','No compatible local notes found. Try importing JSON.')}};
$('forget').onclick=()=>{try{if(confirm('Remove the saved browser copy? Notes in this tab will remain.')){localStorage.removeItem(key);put('msg','Browser copy removed.')}}catch{put('msg','Browser storage unavailable.')}};
