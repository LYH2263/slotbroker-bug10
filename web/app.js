async function j(url, opts) {
  const r = await fetch(url, opts);
  if (!r.ok) throw new Error(await r.text());
  return r.json();
}

async function refresh() {
  const h = await j('/api/health');
  const pools = await j('/api/pools');
  const wait = await j('/api/wait?pool=default');
  document.getElementById('health').textContent =
    `健康=${h.ok} 池=${h.pools} 已租=${h.leased} 等待=${h.waiting}`;
  document.getElementById('pools').textContent = JSON.stringify(pools, null, 2);
  document.getElementById('wait').textContent = JSON.stringify(wait, null, 2);
}

document.getElementById('refresh').onclick = refresh;

document.getElementById('acquire').onclick = async () => {
  const holder = document.getElementById('holder').value;
  const pool = document.getElementById('pool').value;
  const priority = Number(document.getElementById('priority').value || 0);
  const out = await j('/api/acquire', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ pool, holder, priority })
  });
  document.getElementById('acquire-out').textContent = JSON.stringify(out, null, 2);
  await refresh();
};

document.getElementById('renew').onclick = async () => {
  const lease_id = document.getElementById('lease-id').value;
  const holder = document.getElementById('holder').value;
  const out = await j('/api/renew', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ lease_id, holder })
  });
  document.getElementById('lease-out').textContent = JSON.stringify(out, null, 2);
  await refresh();
};

document.getElementById('release').onclick = async () => {
  const lease_id = document.getElementById('lease-id').value;
  const holder = document.getElementById('holder').value;
  await j('/api/release', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ lease_id, holder })
  });
  document.getElementById('lease-out').textContent = 'released';
  await refresh();
};

refresh();
