import { isLoggedIn } from '../api.js';
import { tagsService } from '../services.js';
import { esc, navigate, paginationHtml, showError, showLoading, submitForm } from '../ui.js';

export async function render(root, _params, query) {
  const filters = {
    q: query.get('q') || '',
    sort: query.get('sort') || 'name',
    order: query.get('order') || (query.get('sort') === 'problem_count' ? 'desc' : 'asc'),
    page: query.get('page') || '1',
    limit: query.get('limit') || '12',
  };

  showLoading(root, 'Loading tags...');
  let data;
  try {
    data = await tagsService.list(filters);
  } catch (err) {
    showError(root, err);
    return;
  }

  const loggedIn = isLoggedIn();
  const opt = (val, cur, label = val) =>
    `<option value="${esc(val)}" ${val === cur ? 'selected' : ''}>${esc(label)}</option>`;

  const rows = data.items.map((t) => `
    <tr>
      <td>
        ${loggedIn
          ? `<a href="#/problems?tag=${encodeURIComponent(t.name)}"><strong>${esc(t.name)}</strong></a>`
          : `<strong>${esc(t.name)}</strong>`}
      </td>
      <td>${esc(t.description) || '<span class="muted">-</span>'}</td>
      <td>${t.problem_count}</td>
      ${loggedIn ? `
        <td>
          <div class="actions-row">
            <button class="small secondary" data-edit="${t.id}" data-name="${esc(t.name)}" data-desc="${esc(t.description)}">Edit</button>
            <button class="small danger" data-delete="${t.id}" data-name="${esc(t.name)}">Delete</button>
          </div>
        </td>` : ''}
    </tr>`).join('');

  root.innerHTML = `
    <section class="card">
      <h1>Topic tags</h1>
      <p class="muted">
        ${loggedIn
          ? 'Click any tag to filter your problems, or create, edit, and delete shared tags.'
          : 'Public tag catalog. <a href="#/signup">Sign up</a> or <a href="#/login">log in</a> to track your own problems and manage tags.'}
      </p>

      <form id="tag-filter-form" class="toolbar">
        <label>Search
          <input name="q" value="${esc(filters.q)}" placeholder="Tag name or description...">
        </label>
        <label>Sort by
          <select name="sort">
            ${opt('name', filters.sort, 'Name')}
            ${opt('problem_count', filters.sort, 'Usage count')}
            ${opt('created_at', filters.sort, 'Date added')}
          </select>
        </label>
        <label>Order
          <select name="order">
            ${opt('asc', filters.order, 'Ascending')}
            ${opt('desc', filters.order, 'Descending')}
          </select>
        </label>
        <label>Per page
          <select name="limit">
            ${opt('6', filters.limit, '6')}
            ${opt('12', filters.limit, '12')}
            ${opt('24', filters.limit, '24')}
          </select>
        </label>
        <div class="toolbar-actions">
          <button type="submit">Apply</button>
          <button type="button" class="secondary" id="reset-tag-filters">Reset</button>
        </div>
      </form>

      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Tag</th>
              <th>Description</th>
              <th>Problems</th>
              ${loggedIn ? '<th>Actions</th>' : ''}
            </tr>
          </thead>
          <tbody>${rows || `<tr><td colspan="${loggedIn ? 4 : 3}" class="muted">No matching tags found.</td></tr>`}</tbody>
        </table>
      </div>
      ${paginationHtml(data)}
      <p class="form-msg" id="tag-list-msg"></p>
    </section>

    ${loggedIn ? `
      <div class="grid">
        <section class="card">
          <h2>Add tag</h2>
          <form id="add-tag-form">
            <label>Name <input name="name" required maxlength="40" placeholder="bitmasks"></label>
            <label>Description <input name="description" maxlength="200" placeholder="Short explanation of this topic"></label>
            <button type="submit">Add tag</button>
            <p class="form-msg"></p>
          </form>
        </section>

        <section class="card" id="edit-tag-card" style="display:none;">
          <h2>Edit tag</h2>
          <form id="edit-tag-form">
            <input type="hidden" name="id">
            <label>Name <input name="name" required maxlength="40"></label>
            <label>Description <input name="description" maxlength="200"></label>
            <div class="actions-row">
              <button type="submit">Save tag</button>
              <button type="button" class="secondary" id="cancel-edit-tag">Cancel</button>
            </div>
            <p class="form-msg"></p>
          </form>
        </section>
      </div>` : ''}`;

  const filterForm = root.querySelector('#tag-filter-form');
  filterForm.addEventListener('submit', (e) => {
    e.preventDefault();
    const fd = new FormData(filterForm);
    navigate('/tags', {
      q: fd.get('q'),
      sort: fd.get('sort'),
      order: fd.get('order'),
      limit: fd.get('limit'),
      page: '1',
    });
  });

  root.querySelector('#reset-tag-filters').addEventListener('click', () => navigate('/tags'));

  root.querySelectorAll('[data-page]').forEach((btn) => {
    btn.addEventListener('click', () => navigate('/tags', { ...filters, page: btn.dataset.page }));
  });

  if (!loggedIn) return;

  const addForm = root.querySelector('#add-tag-form');
  addForm.addEventListener('submit', (e) => {
    e.preventDefault();
    submitForm(addForm, async (fd) => {
      await tagsService.create({ name: fd.get('name'), description: fd.get('description') });
      await render(root, _params, query);
    });
  });

  const editCard = root.querySelector('#edit-tag-card');
  const editForm = root.querySelector('#edit-tag-form');

  root.querySelectorAll('[data-edit]').forEach((btn) => {
    btn.addEventListener('click', () => {
      editCard.style.display = 'block';
      editForm.elements.id.value = btn.dataset.edit;
      editForm.elements.name.value = btn.dataset.name;
      editForm.elements.description.value = btn.dataset.desc;
      editCard.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    });
  });

  root.querySelector('#cancel-edit-tag').addEventListener('click', () => {
    editCard.style.display = 'none';
  });

  editForm.addEventListener('submit', (e) => {
    e.preventDefault();
    submitForm(editForm, async (fd) => {
      await tagsService.update(fd.get('id'), {
        name: fd.get('name'),
        description: fd.get('description'),
      });
      await render(root, _params, query);
    });
  });

  root.querySelectorAll('[data-delete]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!confirm(`Delete tag "${btn.dataset.name}"?`)) return;
      btn.disabled = true;
      try {
        await tagsService.remove(btn.dataset.delete);
        await render(root, _params, query);
      } catch (err) {
        btn.disabled = false;
        const msg = root.querySelector('#tag-list-msg');
        msg.textContent = err.message;
        msg.className = 'form-msg err';
      }
    });
  });
}
