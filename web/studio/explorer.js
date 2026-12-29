(()=>{
 const {histories,inspection}=JSON.parse(document.getElementById('snapshot').textContent);
 const byId=id=>document.getElementById(id);
 function add(parent,tag,text){
  const node=document.createElement(tag);node.textContent=text;parent.append(node);return node;
 }
 byId('digest').textContent='histories.json · SHA-256 '+inspection.source_sha256;
 for(const line of inspection.limitations)add(byId('limits'),'li',line);
 let first;
 for(const h of histories){
  const lane=add(byId('lanes'),'div','');
  add(lane,'h3',h.id==='steady'?'Steady':'Disrupted');
  for(const d of h.days){
   const events=d.society.events||[];
   const btn=add(lane,'button',h.id+' · Day '+d.day+' · '+events.length+' events');
   btn.setAttribute('aria-pressed','false');
   if(!first&&h.id==='disrupted'&&events.length)first=btn;
   btn.onclick=()=>{
    for(const b of byId('lanes').querySelectorAll('button'))b.setAttribute('aria-pressed',String(b===btn));
    byId('focusTitle').textContent=h.id+' · Day '+d.day;
    byId('record').textContent=JSON.stringify(d,null,2);
    const list=byId('events');list.replaceChildren();
    if(!events.length)add(list,'p','No events recorded for this day.');
    events.forEach((event,i)=>{
     const token='histories.json:sha256:'+inspection.source_sha256+':'+h.id+':'+d.day+':'+i;
     add(list,'p',event.kind+' · '+event.before+' → '+event.after);
     add(list,'code',token);
     if(h.id==='disrupted'){
      const jump=add(list,'button','Review '+d.day+'-'+i);
      jump.onclick=()=>{
       const target=document.querySelector('[data-id="'+d.day+'-'+i+'"]');
       target.click();byId('actor').focus();
      };
     }
    });
   };
  }
 }
 if(first)first.click();
})();
