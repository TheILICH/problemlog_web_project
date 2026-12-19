import { isLoggedIn, session } from '../api.js';
import { overviewService } from '../services.js';
import { esc, showError, showLoading } from '../ui.js';

export async function render(root) {
  showLoading(root, 'Loading overview...');
  let ov;
  try {
    ov = await overviewService.get();
  } catch (err) {
    showError(root, err);
    return;
  }

  const loggedIn = isLoggedIn();
  const user = session.user();

  const tagChips = ov.top_tags.map((t) => {
    const href = loggedIn
      ? `#/problems?tag=${encodeURIComponent(t.name)}`
      : `#/tags?q=${encodeURIComponent(t.name)}`;
    return `<a class="badge" href="${href}">${esc(t.name)} (${t.problem_count})</a>`;
  }).join('');

  root.innerHTML = `
    <section class="card">
      <h1>Problem Log</h1>
      <p class="muted">
        Track your competitive programming practice, log attempts (AC, WA, TLE...), organize problems by topic tags,
        and keep a review queue for problems that need another pass.
      </p>
      <div class="stat-cards">
        <div class="stat-box">
          <div class="num">${ov.total_tags}</div>
          <div class="muted">Shared topic tags</div>
        </div>
        <div class="stat-box">
          <div class="num">${ov.total_problems}</div>
          <div class="muted">Problems tracked</div>
        </div>
        <div class="stat-box">
          <div class="num">${ov.total_attempts}</div>
          <div class="muted">Attempts logged</div>
        </div>
      </div>
      <div class="actions-row">
        ${loggedIn
          ? `<a class="btn" href="#/problems">Open my problems</a>
             <a class="btn secondary" href="#/review">Review queue</a>
             <a class="btn secondary" href="#/stats">My stats</a>`
          : `<a class="btn" href="#/signup">Create free account</a>
             <a class="btn secondary" href="#/login">Log in</a>
             <a class="btn secondary" href="#/tags">Browse tags as guest</a>`}
      </div>
    </section>

    <div class="grid">
      <section class="card">
        <h2>Popular tags</h2>
        <p>${tagChips || '<span class="muted">No tags yet</span>'}</p>
        <p class="muted"><a href="#/tags">Explore all tags →</a></p>
      </section>

      <section class="card">
        <h2>${loggedIn ? `Signed in as @${esc(user?.username || '')}` : 'Guest vs Account'}</h2>
        ${loggedIn
          ? `<p class="muted">Your personal problem log, attempt history, review queue, stats, and tag management are unlocked.</p>
             <p><a href="#/profile">Manage profile & password →</a></p>`
          : `<p class="muted">As a guest you can view this overview and search, sort, and paginate the public tag catalog.</p>
             <p class="muted">Sign up to log your own problems, record attempts, get personal stats & review reminders, and manage tags.</p>`}
      </section>
    </div>`;
}
