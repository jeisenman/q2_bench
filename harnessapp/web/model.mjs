import {configFields, connections, tools} from './fixtures.mjs';

export function createState(plugin=null) {
  return {
    tab:'configuration', busy:false, saved:Object.fromEntries(configFields.map(f=>[f.key,f.value])), configDrafts:{},
    configFilter:{search:'',service:'all',environment:'all'}, integrationFilter:{search:'',service:'all',environment:'all',status:'all'},
    harnessFilter:'all', configOutcome:'success', releaseOutcome:'pass', fields:structuredClone(configFields),
    connections:structuredClone(connections), tools:structuredClone(tools), skills:structuredClone(plugin?.skills ?? []),
    communication:plugin?.communication ?? '',
    itemDrafts:{}, installedVersion:'0.1.0-preview', releasedVersion:'0.1.0-preview', releaseNumber:0,
    pendingRelease:null, activity:[], workerEnabled:false, workerRefreshedAt:null,
  };
}

export function configDraft(state, key, value) {
  if (!state.fields.some(field=>field.key===key)) throw new Error('Unknown sample field.');
  if (value===state.saved[key]) delete state.configDrafts[key];
  else state.configDrafts[key]=value;
}

export function applyConfiguration(state, outcome=state.configOutcome) {
  if (!['success','failure'].includes(outcome)) throw new Error('Unknown configuration preview outcome.');
  const changes=Object.entries(state.configDrafts);
  if (!changes.length) throw new Error('There are no configuration drafts.');
  for (const [key,value] of changes) {
    if (!value.trim()) throw new Error('Required sample values cannot be empty.');
    const field=state.fields.find(f=>f.key===key);
    if (field.kind==='url') {
      let valid=false; try {const url=new URL(value);valid=value.startsWith('https://')&&url.protocol==='https:'&&!!url.hostname;} catch { /* User-facing validation below. */ }
      if (!valid) throw new Error('Workspace and service URLs must start with https://.');
    }
  }
  Object.assign(state.saved,state.configDrafts);
  state.configDrafts={};
  const targets=new Set(changes.map(([key])=>state.fields.find(f=>f.key===key).target));
  for (const target of targets) {
    const connection=state.connections.find(c=>c.id===target);
    if (!connection) continue;
    connection.result=outcome==='failure'?'failed':'connected';
    connection.previewResult=connection.result;
    connection.refreshedAt=new Date().toISOString(); connection.scope='Simulated endpoint check';
    connection.evidence=outcome==='failure'?'Mock endpoint unavailable. New sample configuration is retained; no rollback occurred.':'Mock endpoint check passed. No real service was contacted.';
  }
  state.activity=[{text:'Sample configuration saved in memory',status:'passed'}, {text:'Mock MCP recreation completed',status:'passed'}, {text:outcome==='failure'?'Simulated endpoint unavailable · new values retained':'Simulated endpoint check passed',status:outcome==='failure'?'failed':'passed'}];
  return {changed:changes.length,failed:outcome==='failure'};
}

export function draftItem(state, kind, id, updated) {
  const original=state[kind].find(item=>item.id===id);
  if (!original) throw new Error('Unknown catalog item.');
  const key=`${kind}:${id}`;
  if (JSON.stringify(original)===JSON.stringify(updated)) delete state.itemDrafts[key];
  else state.itemDrafts[key]=structuredClone(updated);
}

export function validateDraft(state, kind, id) {
  const draft=state.itemDrafts[`${kind}:${id}`];
  if (!draft) throw new Error('Make an edit before applying.');
  if (!draft.description.trim()) throw new Error('The description is required.');
  if (kind==='tools') {
    let schema; try {schema=JSON.parse(draft.schema);} catch {throw new Error('Input schema must be valid JSON.');}
    if (schema.type!=='object') throw new Error('Input schema must describe an object.');
    if (!draft.real.trim()||!draft.mock.trim()) throw new Error('Both implementation examples are required.');
  } else {
    if (!draft.instructions.trim()) throw new Error('Skill instructions are required.');
    if (draft.allowed.some(name=>!state.tools.some(tool=>tool.id===name))) throw new Error('The allowlist contains an unknown tool.');
  }
  return draft;
}

export function applyItem(state, kind, id, outcome=state.releaseOutcome) {
  if (!['pass','failure','conflict'].includes(outcome)) throw new Error('Unknown release preview outcome.');
  if (state.pendingRelease?.status==='pending') throw new Error('Resolve the pending installation conflict before another Apply.');
  const draft=validateDraft(state,kind,id);
  if (outcome==='failure') {
    state.activity=[{text:'CLI build · simulated pass',status:'passed'}, {text:'MCP build · simulated pass',status:'passed'}, {text:'Mock contracts · simulated failure; draft and installed version retained',status:'failed'}];
    return {failed:true,conflict:false};
  }
  const version=`0.1.${++state.releaseNumber}-preview`;
  state.releasedVersion=version;
  const candidate={kind,id,content:structuredClone(draft),version};
  if (outcome==='conflict') {
    state.pendingRelease={...candidate,status:'pending'};
    state.activity=[{text:'Simulated builds and mock contracts passed',status:'passed'}, {text:'Local edit conflict · preview installation paused',status:'failed'}];
    return {failed:false,conflict:true,version};
  }
  install(state,candidate);
  return {failed:false,conflict:false,version};
}

function install(state,candidate) {
  const index=state[candidate.kind].findIndex(item=>item.id===candidate.id);
  state[candidate.kind][index]=structuredClone(candidate.content);
  state.installedVersion=candidate.version;
  delete state.itemDrafts[`${candidate.kind}:${candidate.id}`];
  state.pendingRelease=null;
  state.activity=[{text:'CLI and MCP builds · simulated pass',status:'passed'}, {text:'Mock contract tests · simulated pass',status:'passed'}, {text:`Preview bundle ${candidate.version} installed in memory · qtwo_bench only`,status:'passed'}];
}

export function resolveConflict(state, accept) {
  const candidate=state.pendingRelease;
  if (!candidate||candidate.status!=='pending') throw new Error('No pending preview conflict.');
  if (accept) install(state,candidate);
  else {
    candidate.status='denied';
    state.activity=[{text:'Local edit kept; previous installed bundle and draft retained',status:'passed'}];
  }
}

export function refreshConnection(state,id) {
  const connection=state.connections.find(c=>c.id===id);
  if (!connection) throw new Error('Unknown connection.');
  connection.result=connection.previewResult;
  connection.refreshedAt=new Date().toISOString();
  connection.scope='Simulated probe';
  connection.evidence=connection.result==='failed'?'Mock connection failure. No network request was made.':'Mock connection success. This does not establish real endpoint access.';
}
