import { problemsService } from '../services.js';
import { esc, navigate, paginationHtml, showError, showLoading, statusBadge, submitForm, tagsFromText } from '../ui.js';

export async function render(root, _params, query) {
  const filters = {
    q: query.get('q') || '',
    status: query.get('status') || '',
    tag: query.get('tag') || '',
    min_rating: query.get('min_rating') || '',
    max_rating: query.get('max_rating') || '',
    sort: query.get('sort') || 'created_at',
    order: query.get('order') || 'desc',
    page: query.get('page') || '1',
    limit: query.get('limit') || '10',
  };

  showLoading(root, 'Loading your problems...');
  let data;
  try {
    data = await problemsService.list(filters);
  } catch (err) {
    showError(root, err);
    return;
  }

  const opt = (val, cur, label = val) =>
    `<option value="${esc(val)}" ${val === cur ? 'selected' : ''}>${esc(label)}</option>`;

  const rows = data.items.map((p) => `
    <tr>
      <td>${esc(p.platform)} ${esc(p.external_id)}</td>
      <td><a href="#/problems/${p.id}">${esc(p.title)}</a></td>
      <td>${p.rating ?? '<span class="muted">-</span>'}</td>
      <td>${p.tags.map((t) => `<a class="badge" href="#/problems?tag=${encodeURIComponent(t)}">${esc(t)}</a>`).join('')}</td>
      <td>${statusBadge(p.status)}</td>
      <td><button class="small danger" data-delete="${p.id}" data-title="${esc(p.title)}">Delete</button></td>
    </tr>`).join('');

  root.innerHTML = `
    <section class="card">
      <h1>My problems</h1>
      <form id="filter-form" class="toolbar">
        <label>Search
          <input name="q" value="${esc(filters.q)}" placeholder="Title, ID or notes...">
        </label>
        <label>Status
          <select name="status">
            ${opt('', filters.status, 'All statuses')}
            ${opt('todo', filters.status, 'todo')}
            ${opt('attempted', filters.status, 'attempted')}
            ${opt('solved', filters.status, 'solved')}
          </select>
        </label>
        <label>Tag
          <input name="tag" value="${esc(filters.tag)}" placeholder="dp, math...">
        </label>
        <label>Min rating
          <input name="min_rating" type="number" min="800" max="3500" step="100" value="${esc(filters.min_rating)}" placeholder="800">
        </label>
        <label>Max rating
          <input name="max_rating" type="number" min="800" max="3500" step="100" value="${esc(filters.max_rating)}" placeholder="3500">
        </label>
        <label>Sort by
          <select name="sort">
            ${opt('created_at', filters.sort, 'Date added')}
            ${opt('updated_at', filters.sort, 'Last updated')}
            ${opt('rating', filters.sort, 'Rating')}
            ${opt('title', filters.sort, 'Title')}
            ${opt('external_id', filters.sort, 'Problem ID')}
            ${opt('status', filters.sort, 'Status')}
          </select>
        </label>
        <label>Order
          <select name="order">
            ${opt('desc', filters.order, 'Descending')}
            ${opt('asc', filters.order, 'Ascending')}
          </select>
        </label>
        <label>Per page
          <select name="limit">
            ${opt('5', filters.limit, '5')}
            ${opt('10', filters.limit, '10')}
            ${opt('20', filters.limit, '20')}
          </select>
        </label>
        <div class="toolbar-actions">
          <button type="submit">Apply</button>
          <button type="button" class="secondary" id="reset-filters">Reset</button>
        </div>
      </form>

      <div class="table-wrap">
        <table>
          <thead><tr><th>Problem</th><th>Title</th><th>Rating</th><th>Tags</th><th>Status</th><th></th></tr></thead>
          <tbody>${rows || '<tr><td colspan="6" class="muted">No matching problems found.</td></tr>'}</tbody>
        </table>
      </div>
      ${paginationHtml(data)}
      <p class="form-msg" id="list-msg"></p>
    </section>

    <section class="card">
      <h2>Add problem</h2>
      <form id="add-form">
        <div class="grid">
          <label>Platform <input name="platform" value="codeforces" maxlength="30"></label>
          <label>Problem id <input name="external_id" required maxlength="50" placeholder="4A"></label>
          <label>Title <input name="title" required maxlength="200" placeholder="Watermelon"></label>
          <label>Rating <input name="rating" type="number" min="800" max="3500" step="100" placeholder="800"></label>
        </div>
        <label>Tags, comma separated <input name="tags" placeholder="math, brute force"></label>
        <label>Notes <textarea name="notes" maxlength="2000"></textarea></label>
        <button type="submit">Add problem</button>
        <p class="form-msg"></p>
      </form>
    </section>`;

  const filterForm = root.querySelector('#filter-form');
  filterForm.addEventListener('submit', (e) => {
    e.preventDefault();
    const fd = new FormData(filterForm);
    navigate('/problems', {
      q: fd.get('q'),
      status: fd.get('status'),
      tag: fd.get('tag'),
      min_rating: fd.get('min_rating'),
      max_rating: fd.get('max_rating'),
      sort: fd.get('sort'),
      order: fd.get('order'),
      limit: fd.get('limit'),
      page: '1',
    });
  });

  root.querySelector('#reset-filters').addEventListener('click', () => {
    navigate('/problems');
  });

  root.querySelectorAll('[data-page]').forEach((btn) => {
    btn.addEventListener('click', () => {
      navigate('/problems', { ...filters, page: btn.dataset.page });
    });
  });

  const addForm = root.querySelector('#add-form');
  addForm.addEventListener('submit', (e) => {
    e.preventDefault();
    submitForm(addForm, async (fd) => {
      const rating = fd.get('rating');
      const p = await problemsService.create({
        platform: fd.get('platform'),
        external_id: fd.get('external_id'),
        title: fd.get('title'),
        rating: rating ? Number(rating) : null,
        tags: tagsFromText(fd.get('tags')),
        notes: fd.get('notes'),
      });
      location.hash = `#/problems/${p.id}`;
    });
  });

  root.querySelectorAll('[data-delete]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!confirm(`Delete "${btn.dataset.title}" and all its attempts?`)) return;
      btn.disabled = true;
      btn.textContent = 'Deleting...';
      try {
        await problemsService.remove(btn.dataset.delete);
        await render(root, _params, query);
      } catch (err) {
        btn.disabled = false;
        btn.textContent = 'Delete';
        const msg = root.querySelector('#list-msg');
        msg.textContent = err.message;
        msg.className = 'form-msg err';
      }
    });
  });
}
