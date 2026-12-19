import { session } from '../api.js';
import { profileService } from '../services.js';
import { esc, formatDate, setFlash, showError, showLoading, submitForm } from '../ui.js';

export async function render(root) {
  showLoading(root, 'Loading profile...');
  let user;
  try {
    user = await profileService.getMe();
  } catch (err) {
    showError(root, err);
    return;
  }
  const p = user.profile;

  root.innerHTML = `
    <section class="card">
      <h1>Profile</h1>
      <dl>
        <dt>User id</dt><dd>${user.id}</dd>
        <dt>Username</dt><dd id="username-value">@${esc(user.username)}</dd>
        <dt>Member since</dt><dd>${formatDate(user.created_at)}</dd>
        <dt>Codeforces handle</dt><dd>${esc(p.codeforces_handle) || '<span class="muted">-</span>'}</dd>
        <dt>Target rating</dt><dd>${p.target_rating ?? '<span class="muted">-</span>'}</dd>
        <dt>Bio</dt><dd>${esc(p.bio) || '<span class="muted">-</span>'}</dd>
        <dt>Profile updated</dt><dd>${formatDate(p.updated_at)}</dd>
      </dl>
    </section>

    <div class="grid">
      <section class="card">
        <h2>Change username</h2>
        <form id="username-form">
          <label>New username
            <input name="username" value="${esc(user.username)}" required minlength="3" maxlength="30">
          </label>
          <button type="submit">Save username</button>
          <p class="form-msg"></p>
        </form>
      </section>

      <section class="card">
        <h2>Change password</h2>
        <form id="password-form">
          <label>Current password
            <input name="current_password" type="password" required autocomplete="current-password">
          </label>
          <label>New password
            <input name="new_password" type="password" required minlength="8" maxlength="72" autocomplete="new-password">
          </label>
          <label>Repeat new password
            <input name="repeat_password" type="password" required minlength="8" maxlength="72" autocomplete="new-password">
          </label>
          <button type="submit">Change password</button>
          <p class="form-msg"></p>
        </form>
      </section>

      <section class="card">
        <h2>Edit profile</h2>
        <form id="profile-form">
          <label>Codeforces handle <input name="codeforces_handle" value="${esc(p.codeforces_handle)}" maxlength="24"></label>
          <label>Target rating
            <input name="target_rating" type="number" min="800" max="3500" step="100" value="${p.target_rating ?? ''}">
          </label>
          <label>Bio <textarea name="bio" maxlength="500">${esc(p.bio)}</textarea></label>
          <button type="submit">Save profile</button>
          <p class="form-msg"></p>
        </form>
      </section>
    </div>

    <section class="card">
      <h2>Delete account</h2>
      <p class="muted">Deletes your profile, problems and attempts. This can not be undone.</p>
      <button class="danger" id="delete-account">Delete my account</button>
      <p class="form-msg" id="delete-msg"></p>
    </section>`;

  const usernameForm = root.querySelector('#username-form');
  usernameForm.addEventListener('submit', (e) => {
    e.preventDefault();
    submitForm(usernameForm, async (fd) => {
      const updated = await profileService.updateUsername(fd.get('username'));
      session.setUser(updated);
      window.dispatchEvent(new CustomEvent('session:changed'));
      root.querySelector('#username-value').textContent = '@' + updated.username;
      return `Username changed to @${updated.username}`;
    });
  });

  const passwordForm = root.querySelector('#password-form');
  passwordForm.addEventListener('submit', (e) => {
    e.preventDefault();
    submitForm(passwordForm, async (fd) => {
      if (fd.get('new_password') !== fd.get('repeat_password')) {
        throw new Error('New passwords do not match');
      }
      await profileService.changePassword(fd.get('current_password'), fd.get('new_password'));
      passwordForm.reset();
      return 'Password changed';
    });
  });

  const profileForm = root.querySelector('#profile-form');
  profileForm.addEventListener('submit', (e) => {
    e.preventDefault();
    submitForm(profileForm, async (fd) => {
      const target = fd.get('target_rating');
      await profileService.updateProfile({
        codeforces_handle: fd.get('codeforces_handle'),
        target_rating: target ? Number(target) : null,
        bio: fd.get('bio'),
      });
      await render(root);
    });
  });

  root.querySelector('#delete-account').addEventListener('click', async (e) => {
    if (!confirm('Delete your account and all your data?')) return;
    e.target.disabled = true;
    try {
      await profileService.deleteAccount();
      session.clear();
      setFlash('Your account was deleted.');
      location.hash = '#/signup';
    } catch (err) {
      e.target.disabled = false;
      const msg = root.querySelector('#delete-msg');
      msg.textContent = err.message;
      msg.className = 'form-msg err';
    }
  });
}
