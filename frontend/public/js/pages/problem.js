import { problemsService, tagsService } from '../services.js';
import { esc, formatDate, showError, showLoading, statusBadge, submitForm, tagsFromText } from '../ui.js';

const VERDICTS = ['AC', 'WA', 'TLE', 'MLE', 'RE', 'CE'];
const STATUSES = ['todo', 'attempted', 'solved'];
const BACK = '<p><a href="#/problems">← Back to my problems</a></p>';

export async function render(root, params) {
  showLoading(root);
  let problem, attempts, attachedTags, allTagsPage;
  try {
    [problem, attempts, attachedTags, allTagsPage] = await Promise.all([
      problemsService.get(params.id),
      problemsService.listAttempts(params.id),
      problemsService.listTags(params.id),
      tagsService.list({ limit: 200, sort: 'name', order: 'asc' }),
    ]);
  } catch (err) {
    showError(root, err, BACK);
    return;
  }

  const id = problem.id;
  const attachedIds = new Set(attachedTags.map((t) => t.id));
  const availableTags = allTagsPage.items.filter((t) => !attachedIds.has(t.id));

  const option = (value, current) =>
    `<option value="${value}" ${value === current ? 'selected' : ''}>${value}</option>`;

  const attemptRows = attempts.map((a) => `
    <tr>
      <td>${formatDate(a.attempted_at)}</td>
      <td><span class="badge ${a.verdict === 'AC' ? 'status-solved' : 'status-attempted'}">${esc(a.verdict)}</span></td>
      <td>${a.minutes} min</td>
      <td><button class="small danger" data-attempt="${a.id}">Delete</button></td>
    </tr>`).join('');

  const tagBadges = attachedTags.map((t) => `
    <span class="badge">
      <a href="#/problems?tag=${encodeURIComponent(t.name)}">${esc(t.name)}</a>
      <button type="button" title="Detach tag" data-detach="${t.id}">×</button>
    </span>`).join('');

  root.innerHTML = `
    ${BACK}
    <section class="card">
      <h1>${esc(problem.title)} ${statusBadge(problem.status)}</h1>
      <p class="muted">${esc(problem.platform)} ${esc(problem.external_id)}
        · rating ${problem.rating ?? '-'} · added ${formatDate(problem.created_at)}</p>
      <p>${tagBadges || '<span class="muted">No tags attached</span>'}</p>
      ${availableTags.length ? `
        <form id="attach-tag-form" class="inline" style="max-width: 360px; margin-bottom: 0.5rem;">
          <label>Attach tag
            <select name="tag_id">
              ${availableTags.map((t) => `<option value="${t.id}">${esc(t.name)}</option>`).join('')}
            </select>
          </label>
          <button type="submit" class="small">Attach</button>
          <p class="form-msg"></p>
        </form>` : ''}
      <p class="form-msg" id="tag-msg"></p>
      ${problem.notes ? `<p>${esc(problem.notes)}</p>` : ''}
    </section>

    <div class="grid">
      <section class="card">
        <h2>Attempts</h2>
        <div class="table-wrap">
          <table>
            <thead><tr><th>When</th><th>Verdict</th><th>Time</th><th></th></tr></thead>
            <tbody>${attemptRows || '<tr><td colspan="4" class="muted">No attempts yet</td></tr>'}</tbody>
          </table>
        </div>
        <p class="form-msg" id="attempt-list-msg"></p>
        <form id="attempt-form" class="inline">
          <label>Verdict <select name="verdict">${VERDICTS.map((v) => option(v, 'AC')).join('')}</select></label>
          <label>Minutes <input name="minutes" type="number" min="0" max="1440" value="30" required></label>
          <button type="submit">Log attempt</button>
          <p class="form-msg"></p>
        </form>
      </section>

      <section class="card">
        <h2>Edit problem</h2>
        <form id="edit-form">
          <label>Platform <input name="platform" value="${esc(problem.platform)}" maxlength="30"></label>
          <label>Problem id <input name="external_id" value="${esc(problem.external_id)}" required maxlength="50"></label>
          <label>Title <input name="title" value="${esc(problem.title)}" required maxlength="200"></label>
          <label>Rating <input name="rating" type="number" min="800" max="3500" step="100" value="${problem.rating ?? ''}"></label>
          <label>Status <select name="status">${STATUSES.map((s) => option(s, problem.status)).join('')}</select></label>
          <label>Tags, comma separated <input name="tags" value="${esc(problem.tags.join(', '))}"></label>
          <label>Notes <textarea name="notes" maxlength="2000">${esc(problem.notes)}</textarea></label>
          <button type="submit">Save</button>
          <p class="form-msg"></p>
        </form>
      </section>
    </div>

    <section class="card">
      <button class="danger" id="delete-problem">Delete this problem</button>
      <p class="form-msg" id="delete-msg"></p>
    </section>`;

  const attachForm = root.querySelector('#attach-tag-form');
  if (attachForm) {
    attachForm.addEventListener('submit', (e) => {
      e.preventDefault();
      submitForm(attachForm, async (fd) => {
        await problemsService.attachTag(id, fd.get('tag_id'));
        await render(root, params);
      });
    });
  }

  root.querySelectorAll('[data-detach]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      btn.disabled = true;
      try {
        await problemsService.detachTag(id, btn.dataset.detach);
        await render(root, params);
      } catch (err) {
        btn.disabled = false;
        const msg = root.querySelector('#tag-msg');
        msg.textContent = err.message;
        msg.className = 'form-msg err';
      }
    });
  });

  const attemptForm = root.querySelector('#attempt-form');
  attemptForm.addEventListener('submit', (e) => {
    e.preventDefault();
    submitForm(attemptForm, async (fd) => {
      await problemsService.addAttempt(id, {
        verdict: fd.get('verdict'),
        minutes: Number(fd.get('minutes')),
      });
      await render(root, params);
    });
  });

  const editForm = root.querySelector('#edit-form');
  editForm.addEventListener('submit', (e) => {
    e.preventDefault();
    submitForm(editForm, async (fd) => {
      const rating = fd.get('rating');
      await problemsService.replace(id, {
        platform: fd.get('platform'),
        external_id: fd.get('external_id'),
        title: fd.get('title'),
        rating: rating ? Number(rating) : null,
        status: fd.get('status'),
        tags: tagsFromText(fd.get('tags')),
        notes: fd.get('notes'),
      });
      await render(root, params);
    });
  });

  root.querySelectorAll('[data-attempt]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!confirm('Delete this attempt?')) return;
      btn.disabled = true;
      try {
        await problemsService.deleteAttempt(id, btn.dataset.attempt);
        await render(root, params);
      } catch (err) {
        btn.disabled = false;
        const msg = root.querySelector('#attempt-list-msg');
        msg.textContent = err.message;
        msg.className = 'form-msg err';
      }
    });
  });

  root.querySelector('#delete-problem').addEventListener('click', async (e) => {
    if (!confirm(`Delete "${problem.title}" and all its attempts?`)) return;
    e.target.disabled = true;
    e.target.textContent = 'Deleting...';
    try {
      await problemsService.remove(id);
      location.hash = '#/problems';
    } catch (err) {
      e.target.disabled = false;
      e.target.textContent = 'Delete this problem';
      const msg = root.querySelector('#delete-msg');
      msg.textContent = err.message;
      msg.className = 'form-msg err';
    }
  });
}
