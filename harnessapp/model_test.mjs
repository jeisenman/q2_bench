import test from 'node:test';
import assert from 'node:assert/strict';
import {createState,configDraft,applyConfiguration,draftItem,applyItem,resolveConflict,refreshConnection} from './web/model.mjs';

test('configuration draft is isolated and a failed endpoint keeps the applied value',()=>{
  const state=createState(), key='CAAIRFLOWPASSWORD', before=state.saved[key];
  configDraft(state,key,'example-replacement');
  assert.equal(state.saved[key],before);
  assert.equal(applyConfiguration(state,'failure').failed,true);
  assert.equal(state.saved[key],'example-replacement');
  assert.equal(Object.keys(state.configDrafts).length,0);
  assert.equal(state.connections.find(c=>c.id==='af-ca').result,'failed');
  refreshConnection(state,'af-ca');
  assert.equal(state.connections.find(c=>c.id==='af-ca').result,'failed');
});

test('invalid configuration fails before changing saved values',()=>{
  const state=createState(), before=structuredClone(state.saved);
  configDraft(state,'RA_DATABRICKS_HOST','not-a-url');
  assert.throws(()=>applyConfiguration(state),/https/);
  assert.deepEqual(state.saved,before);
  assert.ok(Object.hasOwn(state.configDrafts,'RA_DATABRICKS_HOST'));
});

test('failed plugin checks preserve the installed tool and draft without releasing a version',()=>{
  const state=createState(), tool=state.tools[0], original=structuredClone(tool);
  draftItem(state,'tools',tool.id,{...tool,description:'A revised sample description.'});
  assert.equal(applyItem(state,'tools',tool.id,'failure').failed,true);
  assert.deepEqual(state.tools[0],original);
  assert.equal(state.installedVersion,'0.1.0-preview');
  assert.equal(state.releasedVersion,'0.1.0-preview');
  assert.ok(state.itemDrafts[`tools:${tool.id}`]);
});

test('conflict denial retains the whole prior version and acceptance installs the complete candidate',()=>{
  const state=createState(), skill=state.skills[0], original=structuredClone(skill);
  draftItem(state,'skills',skill.id,{...skill,instructions:'Revised sample instructions.'});
  const release=applyItem(state,'skills',skill.id,'conflict');
  assert.equal(release.conflict,true);
  resolveConflict(state,false);
  assert.deepEqual(state.skills[0],original);
  assert.equal(state.installedVersion,'0.1.0-preview');
  assert.ok(state.itemDrafts[`skills:${skill.id}`]);
  applyItem(state,'skills',skill.id,'conflict');
  resolveConflict(state,true);
  assert.equal(state.skills[0].instructions,'Revised sample instructions.');
  assert.equal(state.installedVersion,state.releasedVersion);
  assert.equal(state.pendingRelease,null);
});

test('unknown allowlist entries cannot be applied and mock refresh is labeled',()=>{
  const state=createState(), skill=state.skills[0];
  draftItem(state,'skills',skill.id,{...skill,allowed:['unknown_tool']});
  assert.throws(()=>applyItem(state,'skills',skill.id),/unknown tool/);
  refreshConnection(state,'adls-alpha');
  const connection=state.connections.find(c=>c.id==='adls-alpha');
  assert.equal(connection.scope,'Simulated probe');
  assert.match(connection.evidence,/does not establish real endpoint/);
  assert.ok(connection.refreshedAt);
});

test('a pending installation conflict cannot be displaced by another release',()=>{
  const state=createState(), first=state.skills[0], second=state.skills[1];
  draftItem(state,'skills',first.id,{...first,description:'First changed description.'});
  applyItem(state,'skills',first.id,'conflict');
  const pending=structuredClone(state.pendingRelease);
  draftItem(state,'skills',second.id,{...second,description:'Second changed description.'});
  assert.throws(()=>applyItem(state,'skills',second.id,'pass'),/Resolve the pending/);
  assert.deepEqual(state.pendingRelease,pending);
  assert.equal(state.installedVersion,'0.1.0-preview');
});
