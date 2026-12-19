import { session } from '../api.js';
import { authService } from '../services.js';
import { submitForm, takeFlash } from '../ui.js';

function goNext() {
  const next = sessionStorage.getItem('next') || '/problems';
  sessionStorage.removeItem('next');
  location.hash = '#' + next;
}

function authForm(title, button, footer) {
  return `
    <section class="card narrow">
      <h1>${title}</h1>
      ${takeFlash()}
      <form id="auth-form">
        <label>Username
          <input name="username" required minlength="3" maxlength="30" autocomplete="username">
        </label>
        <label>Password
          <input name="password" type="password" required minlength="8" maxlength="72" autocomplete="current-password">
        </label>
        <button type="submit">${button}</button>
        <p class="form-msg"></p>
      </form>
      <p class="muted">${footer}</p>
    </section>`;
}

function bind(root, mode) {
  const form = root.querySelector('#auth-form');
  form.addEventListener('submit', (e) => {
    e.preventDefault();
    submitForm(form, async (fd) => {
      const fn = mode === 'signup' ? authService.signup : authService.login;
      const res = await fn(fd.get('username'), fd.get('password'));
      session.save(res.token, res.user);
      goNext();
    });
  });
}

export function renderLogin(root) {
  root.innerHTML = authForm('Log in', 'Log in',
    'No account yet? <a href="#/signup">Create an account</a>.');
  bind(root, 'login');
}

export function renderSignup(root) {
  root.innerHTML = authForm('Sign up', 'Create account',
    'Username: 3-30 lowercase letters, digits or _. Password: at least 8 characters. Already registered? <a href="#/login">Log in</a>.');
  root.querySelector('input[name="password"]').autocomplete = 'new-password';
  bind(root, 'signup');
}
