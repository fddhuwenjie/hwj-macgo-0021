const health = document.querySelector('#health');
const refresh = document.querySelector('#refresh');
async function checkHealth() {
  health.textContent = '正在连接本地服务'; health.classList.remove('ok');
  try { const response = await fetch('/healthz', { cache: 'no-store' }); if (!response.ok) throw new Error(); health.textContent = '本地服务正常'; health.classList.add('ok'); }
  catch (_) { health.textContent = '本地服务不可用'; }
}

async function loadRound() {
  const response = await fetch('/api/v1/rounds/current', { cache: 'no-store' });
  if (!response.ok) throw new Error(`round HTTP ${response.status}`);
  const round = await response.json();
  document.querySelector('#proposal-id').textContent = `提案 ${round.proposal_id}`;
  document.querySelector('#proposal-title').textContent = round.title;
  document.querySelector('#round-summary').textContent = `第 ${round.round_number} 轮 · 摘要 ${round.frozen_summary} · 参与者快照已冻结`;
  document.querySelector('#blocker-count').textContent = String(round.participants.filter(item => item.verdict === 'pending').length);
  document.querySelector('#evidence-count').textContent = String(round.evidence_nodes);
  document.querySelector('#evidence-status').textContent = round.evidence_valid ? '哈希链完整' : '证据链异常';
}

async function refreshAll() {
  await Promise.allSettled([checkHealth(), loadRound()]);
}

refresh.addEventListener('click', refreshAll);
refreshAll();
