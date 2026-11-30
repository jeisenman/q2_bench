import {configDraft,applyConfiguration} from './model.mjs';
import {environments} from './fixtures.mjs';
import {escape,icon,pill,modal,closeModal,toast,simulateProgress,activityPanel} from './ui.mjs';

export function renderConfiguration(root,state,redraw) {
  const count=Object.keys(state.configDrafts).length;
  const filter=state.configFilter;
  const matching=state.fields.filter(f=>(filter.service==='all'||f.service===filter.service)&&(filter.environment==='all'||f.environment===filter.environment)&&`${f.key} ${f.label} ${f.service}`.toLowerCase().includes(filter.search.toLowerCase()));
  const groups=[...new Set(matching.map(f=>`${f.service}|${f.environment}`))];
  root.innerHTML=`
    <div class="page-heading"><div><p class="eyebrow">PLATFORM / CONFIGURATION</p><h1>Configuration</h1><p class="subheading">Your connections, in one place. Review changes before you apply them.</p></div><div class="actions"><span id="config-draft-count">${count?pill(`${count} draft${count===1?'':'s'}`,'amber'):''}</span><button id="discard-config" class="button" ${!count||state.busy?'disabled':''}>Discard drafts</button><button id="apply-config" class="button primary" ${!count||state.busy?'disabled':''}>${icon('check')}Apply changes</button></div></div>
    <div class="summary-bar"><div class="summary-item">${icon('file')}<div>Machine-local .env<small>In-memory sample store</small></div></div><div class="summary-item">${icon('shield')}<div>Values stay local<small>Sample values reset when the page reloads</small></div></div><div class="summary-right">${pill('No real secrets loaded','green')}</div></div>
    <section class="panel"><div class="panel-heading"><div><h2>Connection settings</h2><p class="panel-description">Reveal sample secrets or type a replacement. Nothing changes until Apply.</p></div>${pill(`${state.fields.length} fields`)}</div>
    <div class="filters"><label class="search">${icon('search')}<input id="config-search" type="search" placeholder="Find a setting…" value="${escape(filter.search)}" aria-label="Find a configuration setting"></label><select id="config-service" aria-label="Filter configuration service"><option value="all">All services</option>${[...new Set(state.fields.map(f=>f.service))].map(name=>`<option ${filter.service===name?'selected':''}>${escape(name)}</option>`).join('')}</select><select id="config-environment" aria-label="Filter configuration environment">${Object.entries(environments).map(([key,label])=>`<option value="${key}" ${filter.environment===key?'selected':''}>${label}</option>`).join('')}</select></div>
    ${groups.map(group=>{const [service,environment]=group.split('|');return `<div class="group-header">${icon(service==='Airflow'?'activity':service==='Snowflake'?'box':'layers')}<strong>${service}</strong><span> / ${environments[environment]}</span></div>${matching.filter(f=>f.service===service&&f.environment===environment).map(f=>fieldRow(f,state)).join('')}`;}).join('')}
    ${!matching.length?'<div class="empty">No settings match these filters.<button class="button" id="clear-config">Clear filters</button></div>':''}
    <div class="panel-footer"><span>${matching.length} settings shown · secrets are excluded from review diffs</span><span>Mock values only</span></div></section>
    <div class="scenario">${icon('code')}<div><strong>Try the Apply flow</strong><p>Save, recreate the MCP process, then check the endpoint—all simulated. A failed check keeps the new sample values.</p></div><label><span class="sr-only">Configuration preview outcome</span><select id="config-outcome"><option value="success" ${state.configOutcome==='success'?'selected':''}>Endpoint passes</option><option value="failure" ${state.configOutcome==='failure'?'selected':''}>Endpoint fails</option></select></label></div>
    ${activityPanel(state.activity)}`;

  root.oninput=event=>{
    if(event.target.dataset.config){configDraft(state,event.target.dataset.config,event.target.value);updateDraftControls(root,state);event.target.closest('.value-wrap').classList.toggle('changed',Object.hasOwn(state.configDrafts,event.target.dataset.config));}
    if(event.target.id==='config-search'){filter.search=event.target.value;redraw();}
  };
  root.onchange=event=>{
    if(event.target.id==='config-service'){filter.service=event.target.value;redraw();}
    if(event.target.id==='config-environment'){filter.environment=event.target.value;redraw();}
    if(event.target.id==='config-outcome')state.configOutcome=event.target.value;
  };
  root.onclick=event=>{
    const reveal=event.target.closest('[data-reveal]');
    if(reveal){const input=document.getElementById(`field-${reveal.dataset.reveal}`);const showing=input.type==='password';input.type=showing?'text':'password';reveal.innerHTML=icon(showing?'hide':'eye');reveal.setAttribute('aria-label',`${showing?'Hide':'Reveal'} sample value for ${reveal.dataset.reveal}`);return;}
    if(event.target.closest('#discard-config')){state.configDrafts={};redraw();toast('Configuration drafts discarded.');}
    if(event.target.closest('#clear-config')){state.configFilter={search:'',service:'all',environment:'all'};redraw();}
    if(event.target.closest('#apply-config'))reviewConfiguration(state,redraw);
  };
}

function fieldRow(field,state) {
  const changed=Object.hasOwn(state.configDrafts,field.key);
  const value=changed?state.configDrafts[field.key]:state.saved[field.key];
  return `<div class="config-row"><div><label class="field-key" for="field-${field.key}">${field.key}</label><div class="field-description">${escape(field.label)}</div></div><div class="value-wrap ${changed?'changed':''}"><input id="field-${field.key}" data-config="${field.key}" type="${field.secret?'password':'text'}" value="${escape(value)}" autocomplete="off" autocapitalize="off" spellcheck="false" aria-label="Sample ${field.key}" ${state.busy?'disabled':''}>${field.secret?`<button class="icon-button" data-reveal="${field.key}" aria-label="Reveal sample value for ${field.key}">${icon('eye')}</button>`:''}</div><div class="field-meta">${pill(field.secret?'Secret':'Setting')}</div></div>`;
}

function updateDraftControls(root,state) {
  const count=Object.keys(state.configDrafts).length;
  root.querySelector('#config-draft-count').innerHTML=count?pill(`${count} draft${count===1?'':'s'}`,'amber'):'';
  root.querySelector('#apply-config').disabled=!count||state.busy;
  root.querySelector('#discard-config').disabled=!count||state.busy;
}

function reviewConfiguration(state,redraw) {
  const changes=Object.entries(state.configDrafts);
  if(!changes.length)return;
  const diff=changes.map(([key,value])=>{const secret=state.fields.find(f=>f.key===key).secret;return `<strong>${key}</strong><pre class="diff"><span class="removed">− ${secret?'[previous sample secret]':escape(state.saved[key])}</span><span class="added">+ ${secret?'[replacement sample secret]':escape(value)}</span></pre>`;}).join('');
  modal('Review configuration changes',`<p class="modal-copy">${changes.length} sample setting${changes.length===1?'':'s'} will change in memory. No .env file is opened or written.</p>${diff}`,[{label:'Keep editing',run:closeModal},{label:'Apply sample changes',primary:true,run:async()=>{
    state.busy=true;redraw();
    try{const result=await simulateProgress('Applying sample configuration',['Save sample values','Recreate mock MCP process','Check mock endpoint'],()=>applyConfiguration(state));toast(result.failed?'Mock endpoint failed. New sample values are retained.':'Sample configuration applied. Mock endpoint check passed.');}
    catch(error){toast(error.message);}
    finally{state.busy=false;redraw();}
  }}],'CONFIGURATION DIFF');
}
