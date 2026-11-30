import {draftItem,validateDraft,applyItem,resolveConflict} from './model.mjs';
import {escape,icon,pill,modal,closeModal,toast,simulateProgress,activityPanel} from './ui.mjs';

export function renderHarness(root,state,redraw) {
  const draftCount=Object.keys(state.itemDrafts).length;
  const visible=state.tools.filter(t=>state.harnessFilter==='all'||t.service===state.harnessFilter);
  root.innerHTML=`
    <div class="page-heading"><div><p class="eyebrow">PLATFORM / HARNESS</p><h1>Harness</h1><p class="subheading">Turn connections into typed tools, then compose them with editable skills.</p></div><div class="actions">${draftCount?pill(`${draftCount} item draft${draftCount===1?'':'s'}`,'amber'):''}${pill('Mock implementations only','green')}</div></div>
    <div class="summary-bar"><div class="summary-item">${icon('box')}<div>Data Engineering<small>One compatible plugin bundle</small></div></div><div class="summary-item">${icon('file')}<div><code>${escape(state.installedVersion)}</code><small>Installed preview version</small></div></div><div class="summary-item">${icon('layers')}<div>qtwo_bench<small>Distribution target · this repository only</small></div></div><div class="summary-right">${pill('Automatic distribution','green')}</div></div>
    <div class="scenario">${icon('code')}<div><strong>Try a plugin Apply</strong><p>Edit a sample tool or skill, review its diff, then simulate build, mock tests, and distribution. Failed checks keep the draft and previous version.</p></div><label><span class="sr-only">Release preview outcome</span><select id="release-outcome"><option value="pass" ${state.releaseOutcome==='pass'?'selected':''}>Release checks pass</option><option value="failure" ${state.releaseOutcome==='failure'?'selected':''}>Mock contract tests fail</option><option value="conflict" ${state.releaseOutcome==='conflict'?'selected':''}>Installation has a conflict</option></select></label></div>
    ${state.pendingRelease?`<section class="panel"><div class="panel-heading"><div><h2>${state.pendingRelease.status==='pending'?'Installation paused':'Local edit kept'}</h2><p class="panel-description">Released preview ${escape(state.pendingRelease.version)} · installed ${escape(state.installedVersion)} · ${state.pendingRelease.status==='pending'?'mock conflict awaits your decision':'previous version retained; draft is still editable'}</p></div>${state.pendingRelease.status==='pending'?'<button class="button" id="review-conflict">Review conflict</button>':pill('No partial update','green')}</div></section>`:''}
    <div class="section-heading"><span class="section-icon">${icon('code')}</span><div><h2>Tools</h2><p class="panel-description">Typed interfaces. Clear descriptions. Matching real and mock contracts.</p></div><select id="tool-service" aria-label="Filter tools by service" style="margin-left:auto"><option value="all">All services</option>${[...new Set(state.tools.map(t=>t.service))].map(s=>`<option ${state.harnessFilter===s?'selected':''}>${escape(s)}</option>`).join('')}</select></div>
    <div class="catalog-grid">${visible.map(t=>toolCard(t,state)).join('')}</div>
    <div class="section-heading"><span class="section-icon">${icon('book')}</span><div><h2>Skills</h2><p class="panel-description">Use each skill on its own. The declared allowlist controls its tool choices.</p></div>${pill(`${state.skills.length} skills & agents`)}</div>
    <div class="catalog-grid">${state.skills.map(s=>skillCard(s,state)).join('')}</div>
    ${activityPanel(state.activity)}
    <p class="notice">Implementation snippets, allowlists, tests, releases, and installation state are editable examples held in this page only. They are not the repository's live tool definitions. Factory orchestration is not connected.</p>`;
  root.oninput=null;
  root.onchange=event=>{if(event.target.id==='release-outcome')state.releaseOutcome=event.target.value;if(event.target.id==='tool-service'){state.harnessFilter=event.target.value;redraw();}};
  root.onclick=event=>{
    const edit=event.target.closest('[data-edit]');if(edit&&!state.busy)openEditor(state,edit.dataset.kind,edit.dataset.edit,redraw);
    const preview=event.target.closest('[data-preview]');if(preview&&!state.busy){if(preview.dataset.kind==='tools')previewTool(state,preview.dataset.preview);else previewSkill(state,preview.dataset.preview,redraw);}
    if(event.target.closest('#review-conflict'))showConflict(state,redraw);
  };
}

function toolCard(tool,state) {
  return `<article class="catalog-card"><div class="card-top"><span class="card-icon">${icon(tool.service==='Airflow'?'activity':'code')}</span>${pill(Object.hasOwn(state.itemDrafts,`tools:${tool.id}`)?'Draft':tool.effects,Object.hasOwn(state.itemDrafts,`tools:${tool.id}`)?'amber':'')}</div><h3>${escape(tool.id)}</h3><p>${escape(tool.description)}</p><div class="card-meta"><span>${escape(tool.service)}</span><span>·</span><span>Real / mock interface</span></div><div class="card-actions"><button data-preview="${tool.id}" data-kind="tools">Preview mock call</button><button data-edit="${tool.id}" data-kind="tools" aria-label="Edit tool ${tool.id}">Edit tool</button></div></article>`;
}

function skillCard(skill,state) {
  return `<article class="catalog-card"><div class="card-top"><span class="card-icon">${icon(skill.kind==='Agent'?'shield':'book')}</span>${pill(Object.hasOwn(state.itemDrafts,`skills:${skill.id}`)?'Draft':skill.kind,Object.hasOwn(state.itemDrafts,`skills:${skill.id}`)?'amber':'')}</div><h3>${escape(skill.title)}</h3><p>${escape(skill.description)}</p><div class="card-meta"><span>${skill.allowed.length} allowed connector tools</span><span>·</span><span>Standalone</span></div><div class="card-actions"><button data-preview="${skill.id}" data-kind="skills">Inspect skill</button><button data-edit="${skill.id}" data-kind="skills" aria-label="Edit ${escape(skill.title)}">${skill.kind==='Agent'?'Edit agent':'Edit skill'}</button></div></article>`;
}

function openEditor(state,kind,id,redraw) {
  const original=state[kind].find(item=>item.id===id);
  const draft=structuredClone(state.itemDrafts[`${kind}:${id}`]||original);
  const isTool=kind==='tools';let section='real';
  const details=isTool?`<div class="filters" style="padding:0 0 15px"><label for="editor-section" class="editor-label" style="margin:0">Editable example</label><select id="editor-section"><option value="real">Go real adapter example</option><option value="mock">Go mock adapter example</option><option value="schema">Input JSON schema</option></select>${pill('Not compiled in this preview')}</div><label class="editor-label"><span id="editor-code-label">Go real adapter example</span><textarea class="code-editor" id="editor-code" spellcheck="false">${escape(draft.real)}</textarea></label><p class="panel-description">Configuration references: ${draft.config.map(escape).join(', ')}<br>Allowed environments: ${draft.environments.map(escape).join(', ')}</p>`:`<label class="editor-label">Instructions<textarea id="editor-instructions" class="code-editor" spellcheck="false">${escape(draft.instructions)}</textarea></label><div class="editor-label">Allowed connector tools<div class="checklist">${state.tools.map(t=>`<label><input type="checkbox" data-allowed="${t.id}" ${draft.allowed.includes(t.id)?'checked':''}><span>${escape(t.id)}</span></label>`).join('')}</div></div><p class="panel-description">Permission, validation, review, and push gates remain required even if instructions change.</p>`;
  modal(`Edit ${isTool?'tool':draft.kind.toLowerCase()}: ${original.title}`,`<p class="modal-copy">Edit this sample in memory. A draft is kept when you close the editor; Apply reviews a diff and simulates release checks.</p><label class="editor-label">${isTool?'When to call this tool':'Description'}<textarea id="editor-description">${escape(draft.description)}</textarea></label>${details}`,[{label:'Discard this draft',run:()=>{delete state.itemDrafts[`${kind}:${id}`];closeModal();redraw();toast('Item draft discarded.');}},{label:'Close editor',run:()=>{closeModal();redraw();}},{label:'Review & Apply',primary:true,run:()=>reviewItem(state,kind,id,redraw)}],isTool?'TOOL EDITOR':'SKILL EDITOR');
  const body=document.getElementById('modal-body');
  body.oninput=event=>{
    if(event.target.id==='editor-description')draft.description=event.target.value;
    if(event.target.id==='editor-code')draft[section]=event.target.value;
    if(event.target.id==='editor-instructions')draft.instructions=event.target.value;
    draftItem(state,kind,id,draft);
  };
  body.onchange=event=>{
    if(event.target.id==='editor-section'){section=event.target.value;body.querySelector('#editor-code').value=draft[section];body.querySelector('#editor-code-label').textContent=event.target.selectedOptions[0].textContent;}
    if(event.target.dataset.allowed){draft.allowed=[...body.querySelectorAll('[data-allowed]:checked')].map(el=>el.dataset.allowed);draftItem(state,kind,id,draft);}
  };
}

function reviewItem(state,kind,id,redraw) {
  let draft;try{draft=validateDraft(state,kind,id);}catch(error){toast(error.message);return;}
  const original=state[kind].find(item=>item.id===id);
  const fields=kind==='tools'?['description','real','mock','schema']:['description','instructions','allowed'];
  const changes=fields.filter(key=>JSON.stringify(original[key])!==JSON.stringify(draft[key]));
  const value=input=>Array.isArray(input)?input.join(', '):input;
  const diff=changes.map(key=>`<h3>${escape(key)}</h3><pre class="diff"><span class="removed">− ${escape(value(original[key]))}</span><span class="added">+ ${escape(value(draft[key]))}</span></pre>`).join('');
  modal('Review plugin changes',`<p class="modal-copy">Apply simulates CLI and MCP builds, mock contract tests, and automatic distribution to the qtwo_bench preview. No source file or actual plugin changes.</p>${diff}`,[{label:'Back to editor',run:()=>openEditor(state,kind,id,redraw)},{label:'Apply preview release',primary:true,run:async()=>{
    state.busy=true;redraw();
    try{const steps=state.releaseOutcome==='failure'?['CLI build · simulated','MCP build · simulated','Mock contract tests · simulated failure']:['CLI build · simulated','MCP build · simulated','Mock contract tests · simulated','Create and distribute preview bundle'];const result=await simulateProgress('Applying preview plugin',steps,()=>applyItem(state,kind,id));if(result.conflict)showConflict(state,redraw);else toast(result.failed?'Mock contract tests failed. Draft and installed version retained.':`Preview ${result.version} installed in memory.`);}
    catch(error){toast(error.message);}
    finally{state.busy=false;redraw();}
  }}],'PLUGIN DIFF');
}

function showConflict(state,redraw) {
  const pending=state.pendingRelease;if(!pending||pending.status!=='pending')return;
  modal('Review installation conflict',`<p class="modal-copy">This is a simulated conflict in qtwo_bench. The preview release is ready, but a local edit blocks installation. The previous version remains installed until you choose.</p><dl class="detail-list"><dt>Target</dt><dd>qtwo_bench</dd><dt>Item</dt><dd><code>${escape(pending.id)}</code></dd><dt>Installed / candidate</dt><dd>${escape(state.installedVersion)} / ${escape(pending.version)}</dd></dl><pre class="diff"><span class="removed">− Local example differs from installed bundle</span><span class="added">+ Candidate includes your reviewed draft</span></pre>`,[{label:'Review later',run:closeModal},{label:'Keep local edit',run:()=>{resolveConflict(state,false);closeModal();redraw();toast('Previous version and local draft retained.');}},{label:'Accept preview overwrite',primary:true,run:()=>{resolveConflict(state,true);closeModal();redraw();toast('Preview candidate installed in memory.');}}],'MOCK CONFLICT');
}

function previewTool(state,id) {
  const tool=state.tools.find(t=>t.id===id);
  modal(`Preview ${tool.id}`,`<p class="modal-copy">Use sample input to view the mock contract. This does not call a real tool or evaluate the editable implementation example.</p><label class="editor-label">Sample input<textarea class="code-editor" id="tool-input" spellcheck="false">${escape(JSON.stringify(tool.sample,null,2))}</textarea></label><h3>Mock output</h3><pre class="diff" id="tool-output">Select Preview result.</pre>`,[{label:'Close',run:closeModal},{label:'Preview result',primary:true,run:()=>{
    const output=document.getElementById('tool-output');
    try{const input=JSON.parse(document.getElementById('tool-input').value);const schema=JSON.parse(tool.schema);if(!input||typeof input!=='object'||Array.isArray(input))throw new Error('Sample input must be an object.');const missing=(schema.required||[]).filter(key=>!Object.hasOwn(input,key));if(missing.length)throw new Error(`Required fields: ${missing.join(', ')}.`);output.textContent=JSON.stringify({mode:'mock',tool:tool.id,...tool.output},null,2);}
    catch(error){output.textContent=error instanceof SyntaxError?'Enter valid JSON sample input.':error.message;}
  }}],'STANDALONE TOOL PREVIEW');
}

function previewSkill(state,id,redraw) {
  const skill=state.skills.find(s=>s.id===id);
  modal(skill.title,`<p class="modal-copy">${escape(skill.description)} Each skill is usable independently in the platform design. This panel inspects the sample; it does not launch an agent.</p><h3>Declared connector tools</h3><div class="card-meta">${skill.allowed.length?skill.allowed.map(name=>pill(name)).join(''):'No connector tools declared in this sample.'}</div><h3 style="margin-top:22px">Instructions</h3><pre class="diff">${escape(skill.instructions)}</pre>`,[{label:'Close',run:closeModal},{label:'Edit sample',primary:true,run:()=>openEditor(state,'skills',id,redraw)}],'STANDALONE SKILL');
}
