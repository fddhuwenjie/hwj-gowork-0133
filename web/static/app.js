const $ = (selector) => document.querySelector(selector);
const $$ = (selector) => [...document.querySelectorAll(selector)];
const api = (path, options = {}) => fetch(`/api/v1${path}`, {headers: {'Content-Type': 'application/json'}, ...options}).then(async (response) => {
  const data = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(data.error?.message || '请求失败');
  return data;
});

function escapeHtml(value) {
  return String(value ?? '').replace(/[&<>'"]/g, (char) => ({'&': '&amp;', '<': '&lt;', '>': '&gt;', "'": '&#39;', '"': '&quot;'}[char]));
}

function setResult(selector, message, kind = '') {
  const target = $(selector);
  target.textContent = message;
  target.className = `inline-result ${kind}`.trim();
}

function showToast(message) {
  const toast = $('#toast');
  toast.textContent = message;
  toast.classList.add('show');
  window.clearTimeout(showToast.timer);
  showToast.timer = window.setTimeout(() => toast.classList.remove('show'), 2600);
}

function formatTime(value) {
  if (!value) return '--';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return String(value).slice(0, 16);
  return date.toLocaleString('zh-CN', {month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit'});
}

function setServiceState(online) {
  $('#service-state-text').textContent = online ? '服务正常' : '服务不可用';
  $('.state-dot').style.background = online ? '#52c48d' : '#e26d76';
}

function renderTemperature(items) {
  $('#metric-violations').textContent = items.reduce((sum, item) => sum + Number(item.violation_count || 0), 0);
  $('#temperature-count').textContent = `${items.length} 条记录`;
  $('#temperature-table').innerHTML = items.length ? items.map((item) => `<tr><td><strong>${escapeHtml(item.container_id)}</strong></td><td>${escapeHtml(item.violation_count)}</td><td>${escapeHtml(item.tube_count)}</td><td>${formatTime(item.first_violation)}</td><td>${formatTime(item.last_violation)}</td></tr>`).join('') : '<tr><td colspan="5" class="empty-cell">暂无温度异常数据</td></tr>';
}

function renderAttention(overdue, temperatures) {
  const items = [];
  if (overdue.length) items.push(`<div class="attention-item"><i class="attention-mark red"></i><div><strong>${overdue.length} 个转运箱超过计划时限</strong><span>请进入回库复核流程，确认样本状态。</span></div></div>`);
  if (temperatures.length) items.push(`<div class="attention-item"><i class="attention-mark"></i><div><strong>${temperatures.length} 个转运箱有温度异常</strong><span>建议先查看温度记录和关联样本管。</span></div></div>`);
  if (!items.length) items.push('<div class="attention-item"><i class="attention-mark green"></i><div><strong>当前没有待处理异常</strong><span>系统会在下一次刷新时重新检查。</span></div></div>');
  $('#attention-list').innerHTML = items.join('');
  $('#metric-overdue').textContent = overdue.length;
}

function renderAudit(items, full = false) {
  $('#metric-audit').textContent = items.length;
  const recent = items.slice(0, 5);
  $('#recent-audit').innerHTML = recent.length ? recent.map((item) => `<div class="event-item"><time class="event-time">${formatTime(item.occurred_at)}</time><div class="event-body"><strong>${escapeHtml(item.action || '系统事件')}</strong><span>${escapeHtml(item.object_type)} / ${escapeHtml(item.object_id)} · ${escapeHtml(item.operator || '系统')}</span></div></div>`).join('') : '<div class="empty-state">暂无审计记录</div>';
  if (full) $('#audit-table').innerHTML = items.length ? items.map((item) => `<tr><td>${formatTime(item.occurred_at)}</td><td>${escapeHtml(item.object_type)} / ${escapeHtml(item.object_id)}</td><td><strong>${escapeHtml(item.action)}</strong></td><td>${escapeHtml(item.operator || '系统')}</td><td>${escapeHtml(JSON.stringify(item.context || {}))}</td></tr>`).join('') : '<tr><td colspan="5" class="empty-cell">暂无审计记录</td></tr>';
}

async function refreshDashboard() {
  $('#last-sync').textContent = new Date().toLocaleTimeString('zh-CN', {hour12: false});
  try {
    const health = await fetch('/healthz');
    if (!health.ok) throw new Error('健康检查失败');
    setServiceState(true);
    const [temperatures, overdue, audits] = await Promise.all([
      api('/query/temperature-violations?limit=20&offset=0'),
      api('/query/overdue-containers?limit=20&offset=0'),
      api('/audit-logs?limit=20&offset=0')
    ]);
    renderTemperature(temperatures.items || []);
    renderAttention(overdue.items || [], temperatures.items || []);
    renderAudit(audits.items || []);
    const containers = new Set((audits.items || []).filter((item) => item.object_type === 'container').map((item) => item.object_id));
    $('#metric-containers').textContent = containers.size;
  } catch (error) {
    setServiceState(false);
    $('#attention-list').innerHTML = `<div class="attention-item"><i class="attention-mark red"></i><div><strong>暂时无法读取运行数据</strong><span>${escapeHtml(error.message)}</span></div></div>`;
  }
}

async function loadFullAudit() {
  try {
    const result = await api('/audit-logs?limit=100&offset=0');
    renderAudit(result.items || [], true);
  } catch (error) { showToast(error.message); }
}

$$('.tab').forEach((tab) => tab.addEventListener('click', () => {
  $$('.tab').forEach((item) => item.classList.toggle('active', item === tab));
  $$('.tab-panel').forEach((panel) => panel.classList.toggle('active', panel.dataset.panel === tab.dataset.tab));
  if (tab.dataset.tab === 'audit') loadFullAudit();
}));
$$('[data-go-tab="audit"]').forEach((button) => button.addEventListener('click', () => $('[data-tab="audit"]').click()));
$('#refresh-btn').addEventListener('click', refreshDashboard);
$('#reload-data').addEventListener('click', refreshDashboard);
$('#audit-refresh').addEventListener('click', loadFullAudit);
$('#query-btn').addEventListener('click', async () => {
  try {
    const result = await api('/query/temperature-violations?limit=20&offset=0');
    renderTemperature(result.items || []);
    setResult('#query-result', `已更新 ${result.items?.length || 0} 条统计`, 'success');
  } catch (error) { setResult('#query-result', error.message, 'error'); }
});

$('#create-box-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const button = event.target.querySelector('button');
  button.disabled = true;
  try {
    await api('/boxes', {method: 'POST', body: JSON.stringify(Object.fromEntries(new FormData(event.target)))});
    setResult('#create-result', '冻存盒创建成功，已写入数据库。', 'success');
    showToast('冻存盒创建成功');
    event.target.reset();
    refreshDashboard();
  } catch (error) { setResult('#create-result', error.message, 'error'); }
  finally { button.disabled = false; }
});

$('#locate-box-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  const values = Object.fromEntries(new FormData(event.target));
  const button = event.target.querySelector('button');
  button.disabled = true;
  try {
    await api(`/boxes/${encodeURIComponent(values.box_id)}/locate`, {method: 'POST', body: JSON.stringify({operator: values.operator})});
    setResult('#locate-result', '冻存盒已定位。', 'success');
    showToast('定位操作完成');
    refreshDashboard();
  } catch (error) { setResult('#locate-result', error.message, 'error'); }
  finally { button.disabled = false; }
});

refreshDashboard();
