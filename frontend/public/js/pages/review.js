import { insightsService } from '../services.js';
import { esc, showError, showLoading } from '../ui.js';

export async function render(root) {
  showLoading(root, 'Loading review queue...');
  let items;
  try {
    items = await insightsService.review();
  } catch (err) {
    showError(root, err);
    return;
  }

  const rows = items.map((p) => `
    <tr>
      <td>${esc(p.platform)} ${esc(p.external_id)}</td>
      <td><a href="#/problems/${p.id}">${esc(p.title)}</a></td>
      <td>${p.rating ?? '<span class="muted">-</span>'}</td>
      <td><span class="badge status-attempted">${esc(p.reason)}</span></td>
      <td><a class="btn small secondary" href="#/problems/${p.id}">Open</a></td>
    </tr>`).join('');

  root.innerHTML = `
    <section class="card">
      <h1>Review queue</h1>
      <p class="muted">Problems where your last attempt failed, or that you solved more than 14 days ago.</p>
      <div class="table-wrap">
        <table>
          <thead><tr><th>Problem</th><th>Title</th><th>Rating</th><th>Why review</th><th></th></tr></thead>
          <tbody>${rows || '<tr><td colspan="5" class="muted">All caught up! Nothing needs review right now.</td></tr>'}</tbody>
        </table>
      </div>
    </section>`;
}
