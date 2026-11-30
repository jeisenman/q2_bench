'use strict';

const records = [];
function add(service, environment, region, target, state, scope, evidence, next, endpoint = '', source = '') {
  records.push({service, environment, region, target, state, scope, evidence, next, endpoint, source});
}
const verified = 'verified', attention = 'attention', unchecked = 'unchecked';
add('Airflow', 'production', 'US', 'US production', verified, 'API + browser', 'An authenticated DAG-status request and an authenticated browser page succeeded.', 'Ready for bounded DAG and task reads.', 'airflow-us01.precisionlender.com');
add('Airflow', 'production', 'Canada', 'Canada production', verified, 'API + browser', 'An authenticated DAG-status request and an authenticated browser page succeeded.', 'Ready for bounded DAG and task reads.', 'airflow-ca02.precisionlender.com');
add('Airflow', 'alpha', 'US', 'Alpha', verified, 'Browser only', 'An authenticated DAG page was visible. Nonproduction MCP API access was not tested.', 'Verify the Alpha API route before using automated API reads.', 'airflow.alpha01.precisionlender.com');
add('Airflow', 'staging', 'US', 'Staging', verified, 'Browser only', 'An authenticated DAG page was visible. Nonproduction MCP API access was not tested.', 'Verify the staging API route before using automated API reads.', 'airflow.staging.precisionlender.com');
add('Databricks', 'production', 'US', 'DE production', verified, 'Identity only', 'The current-user identity request succeeded. Dataset permissions were not tested.', 'Check the required dataset and compute permissions before a workload.', 'pl-databricks-us-prod-01');
add('Databricks', 'preproduction', 'US', 'RA preproduction', verified, 'Identity only', 'The current-user identity request succeeded. Dataset permissions were not tested.', 'Check the required dataset and compute permissions before a workload.', 'pl-databricks-us-rapreprod-01');
add('Data lake', 'production', 'Canada', 'Canada data mart', verified, 'Container listing', 'Contx defines this account for internal-adls-cac01 (InternalDataMartADLS), including group de-prod-ca-02. The US-to-Canada integration test completed a container-list read against this exact account.', 'Resolve the required datastore kind and client/shared group before selecting a dataset.', 'pladls2cacdatamartprod', 'di-scheduling/Deployment/ContxMetadata/production/datastores.json:1356 · internal-adls-cac01');
add('Data lake', 'production', 'US', 'US data mart', verified, 'Container listing', 'Contx defines this account for internal-adls-usprod (InternalDataMartADLS), including group de-prod-us-01. A container-list read succeeded against this exact account.', 'Resolve the required datastore kind and client/shared group before selecting a dataset.', 'pladls2usdatamartprod', 'di-scheduling/Deployment/ContxMetadata/production/datastores.json:284 · internal-adls-usprod');
add('Data lake', 'staging', 'US', 'Staging data mart', unchecked, 'Corrected target', 'Contx defines internal-adls-staging (InternalDataMartADLS), including group de-staging-us-01, on this account. The earlier check used a different account and does not verify this target.', 'Run a new bounded read against the Contx-defined staging account.', 'pladls2usdatamartprodt', 'di-scheduling/Deployment/ContxMetadata/staging/datastores.json:63 · internal-adls-staging');
add('Data lake', 'alpha', 'US', 'Alpha data mart', unchecked, 'Source definition', 'Contx defines internal-adls-alpha (InternalDataMartADLS), including group de-alpha-us-01, on this account. No authenticated read was recorded.', 'Resolve the requested datastore kind and group, then test the exact account.', 'pladls2usdatamartalpha01', 'di-scheduling/Deployment/ContxMetadata/alpha/datastores.json:143 · internal-adls-alpha');
add('Kubernetes', 'production', 'Canada', 'Canada L3 cluster', verified, 'Namespace read', 'The corrected US-to-Canada test fetched isolated credentials, verified the Canada API endpoint, and read the scheduler namespace. The normal kubeconfig stayed unchanged.', 'Use explicit context and isolated KUBECONFIG when fetching credentials.', 'l3-ca02');
add('Kubernetes', 'production', 'US', 'US L3 cluster', attention, 'Timed out', 'The earlier scheduler-pod read timed out. US access was not retested after the Canada credential fix.', 'Run a bounded US read with Azure CLI authentication.', 'l3-us01');
add('Kubernetes', 'alpha', 'US', 'Alpha L3 cluster', unchecked, 'Not tested', 'The cluster and context are configured. No authenticated read was recorded.', 'Verify credentials and make a bounded read.', 'l3-alpha');
add('Kubernetes', 'staging', 'US', 'Staging L3 cluster', unchecked, 'Not tested', 'The cluster and context are configured. No authenticated read was recorded.', 'Verify credentials and make a bounded read.', 'l3-staging');
add('OMS', 'production', 'US', 'US Log Analytics', verified, 'Bounded query', 'A bounded authenticated query against production job evidence succeeded.', 'Ready for scoped read-only evidence queries.', 'pl-oms-us-primary');
add('OMS', 'production', 'Canada', 'Canada Log Analytics', verified, 'Bounded query', 'A bounded authenticated query against production job evidence succeeded.', 'Ready for scoped read-only evidence queries.', 'pl-oms-ca-primary');
add('Azure inventory', 'production', 'Global', 'Production subscription', verified, 'Resource groups', 'An authenticated resource-group list request succeeded.', 'Check resource-level permissions for the requested operation.', 'PrecisionLender Production');
add('Azure inventory', 'preproduction', 'Global', 'RA preproduction subscription', verified, 'Resource groups', 'An authenticated resource-group list request succeeded.', 'Check resource-level permissions for the requested operation.', 'PrecisionLender PreProd');
add('Azure inventory', 'shared', 'Global', 'Data Engineering subscription', verified, 'Resource groups', 'An authenticated resource-group list request succeeded.', 'Check resource-level permissions for the requested operation.', 'PrecisionLender DataScience');
add('Snowflake', 'shared', 'Configured targets', 'Alpha, staging, US production', attention, 'Sign-in required', 'Snowflake was marked unavailable. The CLI requested interactive sign-in; the check was stopped. Individual environments and Cortex were not verified.', 'Complete approved sign-in, then verify each environment with a bounded read.', 'Snowflake / Cortex routes');
add('Resource Discovery', 'shared', 'Internal', 'Client resource service', verified, 'Lookup request', 'The connector returned results. Successful access does not prove that a lookup uniquely identifies a client.', 'Resolve any ambiguous matches before selecting a client resource.', 'Internal Resource Discovery API');
add('Azure DevOps', 'shared', 'Internal', 'Data Engineering project', verified, 'Browser only', 'The authenticated project overview was visible in Chrome.', 'Verify the specific repository or pipeline route before automated work.', 'dev.azure.com/precisionlender');
add('Local sources', 'shared', 'Local', 'Repositories, Contx, lineage', verified, 'File reads', 'Source directories and the staged lineage JSON were readable. Lineage MCP serving and snapshot freshness were not tested.', 'Validate snapshot freshness before lineage analysis.', 'Local filesystem');

const labels = {verified: 'Verified', attention: 'Needs attention', unchecked: 'Not checked'};
const symbols = {verified: '✓', attention: '!', unchecked: '−'};
const environments = {production: 'Production', preproduction: 'Preproduction', staging: 'Staging', alpha: 'Alpha', development: 'Development', shared: 'Shared / local'};
const icons = {Airflow: 'af', Databricks: 'db', 'Data lake': 'dl', Kubernetes: 'k8', OMS: 'om', 'Azure inventory': 'az', Snowflake: 'sf', 'Resource Discovery': 'rd', 'Azure DevOps': 'az', 'Local sources': 'fs'};
const search = document.getElementById('search');
const service = document.getElementById('service');
const environment = document.getElementById('environment');
const tbody = document.getElementById('connections');
const dialog = document.getElementById('detail-dialog');
let statusFilter = 'all';

function escape(value) {
  return String(value).replace(/[&<>"']/g, character => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[character]));
}
function badge(state) {
  return `<span class="status ${state}"><span aria-hidden="true">${symbols[state]}</span>${labels[state]}</span>`;
}
function render() {
  const query = search.value.trim().toLowerCase();
  const matching = records.map((record, index) => ({record, index})).filter(({record}) =>
    (statusFilter === 'all' || record.state === statusFilter) &&
    (service.value === 'all' || record.service === service.value) &&
    (environment.value === 'all' || record.environment === environment.value) &&
    `${record.service} ${record.target} ${record.endpoint} ${record.region} ${environments[record.environment]}`.toLowerCase().includes(query));
  tbody.innerHTML = matching.map(({record: r, index}) => `<tr>
    <td><div class="connection"><span class="service-icon" aria-hidden="true">${icons[r.service]}</span><div><div class="connection-name">${escape(r.service)} · ${escape(r.target)}</div><div class="connection-target">${escape(r.endpoint)}</div></div></div></td>
    <td><div class="environment"><span class="env-mark" aria-hidden="true"></span>${environments[r.environment]}</div><span class="region">${escape(r.region)}</span></td>
    <td>${badge(r.state)}</td><td class="scope">${escape(r.scope)}</td>
    <td><button class="details-button" data-index="${index}" aria-label="View evidence for ${escape(r.service)} ${escape(r.target)}">Details</button></td></tr>`).join('');
  document.getElementById('empty').hidden = matching.length > 0;
  document.getElementById('result-count').textContent = `Showing ${matching.length} of ${records.length} connections`;
}
function showDetail(index) {
  const r = records[index];
  if (!r) return;
  document.getElementById('detail-content').innerHTML = `${badge(r.state)}<h2 id="detail-title">${escape(r.service)}</h2><p class="detail-sub">${escape(r.target)} · ${escape(r.region)}</p><dl><dt>Resource / endpoint</dt><dd>${escape(r.endpoint)}</dd>${r.source ? `<dt>Target definition</dt><dd>${escape(r.source)}</dd>` : ''}<dt>Check scope</dt><dd>${escape(r.scope)}</dd><dt>Saved evidence</dt><dd>${escape(r.evidence)}</dd><dt>Next step</dt><dd>${escape(r.next)}</dd></dl>`;
  dialog.showModal();
}
for (const name of [...new Set(records.map(r => r.service))].sort()) {
  const option = document.createElement('option'); option.value = name; option.textContent = name; service.append(option);
}
for (const [state, id] of [['verified','verified-count'], ['attention','attention-count'], ['unchecked','unchecked-count']]) {
  document.getElementById(id).textContent = records.filter(r => r.state === state).length;
}
for (const id of ['total-count', 'all-tab-count', 'nav-count']) document.getElementById(id).textContent = records.length;
document.getElementById('attention-tab-count').textContent = records.filter(r => r.state === attention).length;
document.getElementById('unchecked-tab-count').textContent = records.filter(r => r.state === unchecked).length;
document.querySelectorAll('.tab').forEach(button => button.addEventListener('click', () => {
  statusFilter = button.dataset.filter;
  document.querySelectorAll('.tab').forEach(tab => {const active = tab === button; tab.classList.toggle('selected', active); tab.setAttribute('aria-pressed', String(active));});
  render();
}));
search.addEventListener('input', render); service.addEventListener('change', render); environment.addEventListener('change', render);
tbody.addEventListener('click', event => {const button = event.target.closest('button[data-index]'); if (button) showDetail(Number(button.dataset.index));});
document.getElementById('close-detail').addEventListener('click', () => dialog.close());
document.getElementById('clear').addEventListener('click', () => {search.value = ''; service.value = 'all'; environment.value = 'all'; document.querySelector('[data-filter="all"]').click();});
dialog.addEventListener('click', event => {if (event.target === dialog) {const bounds = dialog.getBoundingClientRect(); if (event.clientX < bounds.left || event.clientX > bounds.right || event.clientY < bounds.top || event.clientY > bounds.bottom) dialog.close();}});
render();
