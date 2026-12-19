import { isLoggedIn, session } from './api.js';
import { authService } from './services.js';
import { esc, setFlash } from './ui.js';
import * as homePage from './pages/home.js';
import * as authPages from './pages/auth.js';
import * as tagsPage from './pages/tags.js';
import * as problemsPage from './pages/problems.js';
import * as problemPage from './pages/problem.js';
import * as statsPage from './pages/stats.js';
import * as reviewPage from './pages/review.js';
import * as profilePage from './pages/profile.js';

const routes = [
  { path: '/home', render: homePage.render },
  { path: '/login', render: authPages.renderLogin, guest: true },
  { path: '/signup', render: authPages.renderSignup, guest: true },
  { path: '/tags', render: tagsPage.render },
  { path: '/problems', render: problemsPage.render, protected: true },
  { path: '/problems/:id', render: problemPage.render, protected: true },
  { path: '/stats', render: statsPage.render, protected: true },
  { path: '/review', render: reviewPage.render, protected: true },
  { path: '/profile', render: profilePage.render, protected: true },
];

const app = document.getElementById('app');
const nav = document.getElementById('nav');

// split hash into pathname and query params so reload keeps filters
function parseHash() {
  const raw = location.hash.slice(1) || (isLoggedIn() ? '/problems' : '/home');
  const qIndex = raw.indexOf('?');
  const pathname = (qIndex === -1 ? raw : raw.slice(0, qIndex)) || '/home';
  const query = new URLSearchParams(qIndex === -1 ? '' : raw.slice(qIndex + 1));
  return { raw, pathname, query };
}

function match(pathname) {
  const parts = pathname.split('/').filter(Boolean);
  for (const route of routes) {
    const rparts = route.path.split('/').filter(Boolean);
    if (rparts.length !== parts.length) continue;
    const params = {};
    const ok = rparts.every((p, i) => {
      if (p.startsWith(':')) {
        params[p.slice(1)] = decodeURIComponent(parts[i]);
        return true;
      }
      return p === parts[i];
    });
    if (ok) return { route, params };
  }
  return null;
}

function renderNav(pathname) {
  const link = (href, text) =>
    `<a href="#${href}" class="${pathname === href || pathname.startsWith(href + '/') ? 'active' : ''}">${text}</a>`;

  if (isLoggedIn()) {
    const user = session.user();
    nav.innerHTML = `
      ${link('/home', 'Home')}
      ${link('/problems', 'My problems')}
      ${link('/review', 'Review')}
      ${link('/stats', 'Stats')}
      ${link('/tags', 'Tags')}
      ${link('/profile', 'Profile')}
      <span class="who">${user ? '@' + esc(user.username) : ''}</span>
      <button class="link" id="logout">Log out</button>`;
    nav.querySelector('#logout').addEventListener('click', logout);
  } else {
    nav.innerHTML = `
      ${link('/home', 'Home')}
      ${link('/tags', 'Tags')}
      ${link('/login', 'Log in')}
      ${link('/signup', 'Sign up')}`;
  }
}

async function logout() {
  try {
    await authService.logout();
  } catch {
    // clear local session even if server already rejected token
  }
  session.clear();
  setFlash('You have been logged out.');
  location.hash = '#/login';
}

async function router() {
  const { raw, pathname, query } = parseHash();
  const found = match(pathname);
  if (!found) {
    renderNav(pathname);
    app.innerHTML = '<div class="card"><h1>Page not found</h1><a href="#/home">Go home</a></div>';
    return;
  }
  const { route, params } = found;

  if (route.protected && !isLoggedIn()) {
    session.clear();
    sessionStorage.setItem('next', raw);
    location.hash = '#/login';
    return;
  }
  if (route.guest && isLoggedIn()) {
    location.hash = '#/problems';
    return;
  }

  renderNav(pathname);
  app.innerHTML = '';
  await route.render(app, params, query);
}

window.addEventListener('auth:expired', () => {
  if (location.hash.startsWith('#/login')) return;
  setFlash('Your session has expired, please log in again.');
  sessionStorage.setItem('next', location.hash.slice(1));
  location.hash = '#/login';
});

window.addEventListener('session:changed', () => renderNav(parseHash().pathname));
window.addEventListener('hashchange', router);
router();
