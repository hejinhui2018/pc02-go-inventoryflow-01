const nodes = {
  warehouse: document.querySelector('#warehouse'), status: document.querySelector('#status'), positions: document.querySelector('#positions'), variances: document.querySelector('#variances'),
  skuCount: document.querySelector('#sku-count'), totalUnits: document.querySelector('#total-units'), openCounts: document.querySelector('#open-counts'), openRecons: document.querySelector('#open-recons'), updatedAt: document.querySelector('#updated-at')
};

async function request(path) {
  const response = await fetch(path, { headers: { Accept: 'application/json' } });
  if (!response.ok) throw new Error((await response.json()).error || `HTTP ${response.status}`);
  return response.json();
}

function setStatus(message, error = false) {
  nodes.status.textContent = message;
  nodes.status.classList.toggle('error', error);
}

async function loadWarehouses() {
  const { items } = await request('/api/warehouses');
  nodes.warehouse.replaceChildren(...items.map(item => new Option(`${item.code} · ${item.name}`, item.id)));
  if (!items.length) { setStatus('尚未创建仓库', true); return false; }
  return true;
}

function renderPositions(items) {
  if (!items.length) {
    const row = document.createElement('tr'); row.innerHTML = '<td colspan="3" class="empty">暂无库存位置</td>'; nodes.positions.replaceChildren(row); return;
  }
  nodes.positions.replaceChildren(...items.map(item => {
    const row = document.createElement('tr');
    const code = document.createElement('td'); code.textContent = item.code;
    const name = document.createElement('td'); name.textContent = item.name;
    const quantity = document.createElement('td'); quantity.className = 'number'; quantity.textContent = item.quantity.toLocaleString('zh-CN');
    row.append(code, name, quantity); return row;
  }));
}

function renderVariances(rows) {
  if (!rows.length) { const empty = document.createElement('div'); empty.className = 'empty'; empty.textContent = '当前没有待处理差异'; nodes.variances.replaceChildren(empty); return; }
  nodes.variances.replaceChildren(...rows.slice(0, 12).map(row => {
    const item = document.createElement('div'); item.className = 'variance';
    const title = document.createElement('strong'); title.textContent = row.sku_code;
    const detail = document.createElement('span'); detail.textContent = `账面 ${row.expected_qty} · 实盘 ${row.observed_qty}`;
    const qty = document.createElement('span'); qty.className = 'qty'; qty.textContent = row.variance_qty > 0 ? `+${row.variance_qty}` : `${row.variance_qty}`;
    item.append(title, qty, detail); return item;
  }));
}

async function refresh() {
  const id = nodes.warehouse.value; if (!id) return;
  setStatus('正在刷新');
  try {
    const [dashboard, variances] = await Promise.all([request(`/api/dashboard?warehouse_id=${encodeURIComponent(id)}`), request(`/api/variances?warehouse_id=${encodeURIComponent(id)}`)]);
    nodes.skuCount.textContent = dashboard.sku_count.toLocaleString('zh-CN'); nodes.totalUnits.textContent = dashboard.total_units.toLocaleString('zh-CN'); nodes.openCounts.textContent = dashboard.open_counts.toLocaleString('zh-CN'); nodes.openRecons.textContent = dashboard.open_reconciliations.toLocaleString('zh-CN'); nodes.updatedAt.textContent = new Date(dashboard.generated_at).toLocaleString('zh-CN');
    renderPositions(dashboard.top_positions || []); renderVariances(variances.rows || []); setStatus('数据已更新');
  } catch (error) { setStatus(error.message, true); }
}

nodes.warehouse.addEventListener('change', refresh);
document.querySelector('#refresh').addEventListener('click', refresh);

(async () => { try { if (await loadWarehouses()) await refresh(); } catch (error) { setStatus(error.message, true); } })();
