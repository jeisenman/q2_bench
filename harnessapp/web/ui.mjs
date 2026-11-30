export const escape = value => String(value??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const paths={
  key:'M8 15a5 5 0 1 1 4-8L22 7v4h-3v3h-3l-2-2M7 7h.01',
  activity:'M3 12h4l3-8 4 16 3-8h4',
  layers:'m12 3 10 5-10 5L2 8l10-5Zm-9 9 9 5 9-5M3 16l9 5 9-5',
  box:'m12 3 9 5v9l-9 5-9-5V8l9-5Zm0 10v9M3 8l9 5 9-5M7 5.8l9 5',
  shield:'m12 3 8 3v6c0 4-4 7-8 9-4-2-8-5-8-9V6l8-3Zm-4 9 3 3 5-6',
  info:'M12 11v6m0-10h.01M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0',
  close:'m6 6 12 12M6 18 18 6',
  check:'m5 12 4 4L19 6',
  refresh:'M20 7v5h-5M4 17v-5h5M5 8a8 8 0 0 1 13-3l2 3M4 16l2 3a8 8 0 0 0 13-3',
  search:'M21 21l-5-5M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0',
  eye:'M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12Zm13 0a3 3 0 1 1-6 0 3 3 0 0 1 6 0',
  hide:'m3 3 18 18M10 5c7-2 12 7 12 7s-1 3-5 5M6 6c-3 2-4 6-4 6s4 7 10 7c1 0 2 0 3-1M10 10a3 3 0 0 0 4 4',
  code:'m8 6-6 6 6 6m8-12 6 6-6 6m-3-15-2 18',
  book:'M12 5v16M3 3h5c2 0 4 1 4 2 0-1 2-2 4-2h5v16h-5c-2 0-4 1-4 2 0-1-2-2-4-2H3V3Z',
  terminal:'m5 6 5 5-5 5m8 1h6',
  clock:'M12 8v5l3 2M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0',
  pause:'M8 5v14M16 5v14',
  play:'m7 4 13 8-13 8V4Z',
  file:'M14 2H5v20h14V7l-5-5Zm0 0v6h5M8 12h8M8 16h6',
};
export function icon(name) {return `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${paths[name]||paths.box}"/></svg>`;}
export function hydrateIcons(root=document) {root.querySelectorAll('[data-icon]').forEach(el=>el.innerHTML=icon(el.dataset.icon));}
export function pill(label,tone='') {return `<span class="pill ${tone}">${escape(label)}</span>`;}
export function statusBadge(result,simulated=false) {return result==='connected'?pill(simulated?'Mock passed':'Saved verified','green'):result==='failed'?pill(simulated?'Mock failed':'Needs attention','amber'):pill('Not checked');}
export function timeLabel(iso) {return iso?new Intl.DateTimeFormat(undefined,{hour:'numeric',minute:'2-digit',second:'2-digit'}).format(new Date(iso)):'Saved Nov 24';}
let toastTimer;
export function toast(message) {const el=document.getElementById('toast');el.textContent=message;el.hidden=false;clearTimeout(toastTimer);toastTimer=setTimeout(()=>el.hidden=true,4500);}
export function closeModal() {document.getElementById('modal').close();}
export function modal(title,body,actions=[],eyebrow='MOCK PREVIEW') {
  document.getElementById('modal-title').textContent=title;
  document.getElementById('modal-eyebrow').textContent=eyebrow;
  const modalBody=document.getElementById('modal-body');modalBody.oninput=null;modalBody.onchange=null;modalBody.innerHTML=body;
  const footer=document.getElementById('modal-actions');footer.replaceChildren();
  for (const action of actions) {const button=document.createElement('button');button.type='button';button.className=`button ${action.primary?'primary':''} ${action.danger?'danger':''}`;button.textContent=action.label;button.addEventListener('click',action.run);footer.append(button);}
  const dialog=document.getElementById('modal');if(!dialog.open)dialog.showModal();
  hydrateIcons(dialog);
}
export async function simulateProgress(title,steps,work) {
  modal(title,'<p class="modal-copy">This sequence is simulated. It does not build code, restart a process, or write files.</p><div id="progress-steps" aria-live="polite"></div>',[]);
  const dialog=document.getElementById('modal');const preventEscape=event=>event.preventDefault();dialog.addEventListener('cancel',preventEscape);document.getElementById('modal-close').disabled=true;
  try {for(let i=0;i<steps.length;i++){document.getElementById('progress-steps').innerHTML=steps.map((step,index)=>`<div class="progress-item ${index<=i?'active':''}">${icon(index<i?'check':index===i?'refresh':'clock')}${escape(step)}</div>`).join('');await new Promise(resolve=>setTimeout(resolve,280));}return work();}
  finally{dialog.removeEventListener('cancel',preventEscape);document.getElementById('modal-close').disabled=false;closeModal();}
}
export function activityPanel(activity) {return activity.length?`<section class="panel"><div class="panel-heading"><h2>Latest preview activity</h2>${pill('Simulated')}</div><div class="activity">${activity.map(row=>`<div class="activity-row ${row.status==='failed'?'failed':''}">${icon(row.status==='failed'?'info':'check')}<span>${escape(row.text)}</span></div>`).join('')}</div></section>`:'';}
