document.addEventListener('DOMContentLoaded', () => {
  const tabs = document.querySelectorAll('.tab');
  const panels = document.querySelectorAll('.panel');
  tabs.forEach(tab => {
    tab.addEventListener('click', () => {
      tabs.forEach(t => t.classList.remove('active'));
      panels.forEach(p => p.classList.remove('active'));
      tab.classList.add('active');
      document.getElementById(tab.dataset.tab + '-panel').classList.add('active');
    });
  });

  const form = document.getElementById('create-transport-form');
  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const submitBtn = document.getElementById('submit-btn');
    submitBtn.disabled = true;
    const msgEl = document.getElementById('form-message');
    msgEl.textContent = '';
    const boxIds = document.getElementById('boxids').value.split(',').map(s => parseInt(s.trim())).filter(n => !isNaN(n));
    const payload = {
      barcode: document.getElementById('barcode').value,
      route_plan: document.getElementById('route').value,
      planned_duration_min: parseInt(document.getElementById('duration').value),
      box_ids: boxIds
    };
    try {
      const resp = await fetch('/api/transports', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      });
      const data = await resp.json();
      if (resp.ok) {
        msgEl.textContent = '创建成功，ID: ' + data.id;
      } else {
        msgEl.textContent = '错误: ' + (data.error || '未知错误');
      }
    } catch (err) {
      msgEl.textContent = '网络错误: ' + err.message;
    } finally {
      submitBtn.disabled = false;
    }
  });

  document.getElementById('btn-overtemp').addEventListener('click', async () => {
    const resultEl = document.getElementById('query-result');
    resultEl.textContent = '加载中...';
    try {
      const resp = await fetch('/api/query/overtemp-summary');
      const data = await resp.json();
      resultEl.innerHTML = '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
    } catch (err) {
      resultEl.textContent = '错误: ' + err.message;
    }
  });

  document.getElementById('btn-overdue').addEventListener('click', async () => {
    const resultEl = document.getElementById('query-result');
    resultEl.textContent = '加载中...';
    try {
      const resp = await fetch('/api/query/overdue-transports');
      const data = await resp.json();
      if (Array.isArray(data) && data.length === 0) {
        resultEl.textContent = '暂无超时转运箱';
      } else {
        resultEl.innerHTML = '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
      }
    } catch (err) {
      resultEl.textContent = '错误: ' + err.message;
    }
  });
});
