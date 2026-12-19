import { insightsService } from '../services.js';
import { esc, showError, showLoading } from '../ui.js';

export async function render(root) {
  showLoading(root, 'Loading stats...');
  let st;
  try {
    st = await insightsService.stats();
  } catch (err) {
    showError(root, err);
    return;
  }

  const pct = st.total > 0 ? Math.round((st.solved / st.total) * 100) : 0;

  const tagRows = st.by_tag.map((t) => {
    const p = t.total > 0 ? Math.round((t.solved / t.total) * 100) : 0;
    return `
      <tr>
        <td><a href="#/problems?tag=${encodeURIComponent(t.tag)}">${esc(t.tag)}</a></td>
        <td>${t.solved} / ${t.total}</td>
        <td style="width:45%">
          <div class="bar-track"><div class="bar-fill" style="width:${p}%"></div></div>
        </td>
      </tr>`;
  }).join('');

  const ratingRows = st.by_rating.map((r) => {
    const p = r.total > 0 ? Math.round((r.solved / r.total) * 100) : 0;
    return `
      <tr>
        <td>${esc(r.bucket)}</td>
        <td>${r.solved} / ${r.total}</td>
        <td style="width:45%">
          <div class="bar-track"><div class="bar-fill" style="width:${p}%"></div></div>
        </td>
      </tr>`;
  }).join('');

  root.innerHTML = `
    <section class="card">
      <h1>My progress stats</h1>
      <div class="stat-cards">
        <div class="stat-box"><div class="num">${st.total}</div><div class="muted">Total problems</div></div>
        <div class="stat-box"><div class="num">${st.solved}</div><div class="muted">Solved</div></div>
        <div class="stat-box"><div class="num">${pct}%</div><div class="muted">Completion rate</div></div>
      </div>
      <div class="bar-track"><div class="bar-fill" style="width:${pct}%"></div></div>
    </section>

    <div class="grid">
      <section class="card">
        <h2>By tag</h2>
        <table>
          <thead><tr><th>Tag</th><th>Solved</th><th>Progress</th></tr></thead>
          <tbody>${tagRows || '<tr><td colspan="3" class="muted">No tagged problems yet.</td></tr>'}</tbody>
        </table>
      </section>

      <section class="card">
        <h2>By rating</h2>
        <table>
          <thead><tr><th>Range</th><th>Solved</th><th>Progress</th></tr></thead>
          <tbody>${ratingRows || '<tr><td colspan="3" class="muted">No rated problems yet.</td></tr>'}</tbody>
        </table>
      </section>
    </div>`;
}
