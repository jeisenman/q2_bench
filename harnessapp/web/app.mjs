import {createState,refreshConnection} from './model.mjs';
import {renderConfiguration} from './configuration.mjs';
import {renderIntegration} from './integration.mjs';
import {renderHarness} from './harness.mjs';
import {hydrateIcons,toast,closeModal} from './ui.mjs';

let plugin=null;
let pluginUnavailable=false;
let state=createState();
const view=document.getElementById('view');
const renderers={configuration:renderConfiguration,integration:renderIntegration,harness:renderHarness};

function redraw() {
  const focused=document.activeElement;
  const focusedId=focused?.id;
  let selection=null;
  if(focused instanceof HTMLInputElement&&typeof focused.selectionStart==='number')selection=[focused.selectionStart,focused.selectionEnd];
  const label=state.tab[0].toUpperCase()+state.tab.slice(1);
  document.getElementById('breadcrumb').textContent=label;
  document.title=`${label} · DE Harness preview`;
  document.getElementById('sidebar-version').textContent=state.installedVersion;
  document.querySelectorAll('[data-tab]').forEach(button=>{const active=button.dataset.tab===state.tab;button.classList.toggle('selected',active);button.setAttribute('aria-selected',String(active));button.tabIndex=active?0:-1;button.disabled=state.busy;});
  document.getElementById('reset-preview').disabled=state.busy;
  view.setAttribute('aria-labelledby',`tab-${state.tab}`);
  renderers[state.tab](view,state,redraw);
  if(focusedId){const next=document.getElementById(focusedId);if(next&&view.contains(next)){next.focus({preventScroll:true});if(selection&&next instanceof HTMLInputElement)next.setSelectionRange(...selection);}}
}

function navigate(tab) {
  if(state.busy||!renderers[tab])return;
  state.tab=tab;history.replaceState(null,'',`#${tab}`);redraw();window.scrollTo({top:0,behavior:'auto'});
}

document.querySelectorAll('[data-tab]').forEach(button=>{
  button.addEventListener('click',()=>navigate(button.dataset.tab));
  button.addEventListener('keydown',event=>{
    const tabs=[...document.querySelectorAll('[data-tab]')];const index=tabs.indexOf(button);
    const next=event.key==='ArrowDown'?(index+1)%tabs.length:event.key==='ArrowUp'?(index+tabs.length-1)%tabs.length:event.key==='Home'?0:event.key==='End'?tabs.length-1:null;
    if(next!==null&&!state.busy){event.preventDefault();tabs[next].focus();navigate(tabs[next].dataset.tab);}
  });
});
document.getElementById('reset-preview').addEventListener('click',()=>{
  const tab=state.tab;
  state=createState(plugin);
  state.tab=tab;
  state.pluginUnavailable=pluginUnavailable;
  redraw();
  toast('Preview reset. All sample changes were discarded.');
});
document.getElementById('modal-close').addEventListener('click',()=>{if(!state.busy){closeModal();redraw();}});
document.getElementById('modal').addEventListener('close',()=>{if(!document.getElementById('modal').open)redraw();});
window.addEventListener('hashchange',()=>{const tab=location.hash.slice(1);if(renderers[tab])navigate(tab);});

setInterval(()=>{
  if(!state.workerEnabled||state.busy)return;
  state.connections.forEach(c=>refreshConnection(state,c.id));
  state.workerRefreshedAt=new Date().toISOString();
  if(state.tab==='integration')redraw();
},30000);

const startTab=location.hash.slice(1);if(renderers[startTab])state.tab=startTab;
hydrateIcons();redraw();
fetch('/api/status').then(response=>{if(!response.ok)throw new Error('Preview status unavailable');return response.json();}).then(status=>{
  document.getElementById('server-status').textContent=status.mode==='mock'&&!status.realSecrets&&!status.realExecution?'Go server · read-only mock API':'Unexpected preview mode';
}).catch(()=>{document.getElementById('server-status').textContent='Preview API unavailable';});
fetch('/api/plugin').then(response=>{
  if(!response.ok)throw new Error('Plugin catalog unavailable');
  return response.json();
}).then(catalog=>{
  plugin=catalog;
  state.skills=structuredClone(plugin.skills);
  state.communication=plugin.communication;
}).catch(()=>{pluginUnavailable=true;state.pluginUnavailable=true;}).finally(()=>{
  if(state.tab==='harness'&&!state.busy)redraw();
});
