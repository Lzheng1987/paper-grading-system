/* 全局通用 JS 工具 */
const API = '/api';

async function api(path, opts = {}) {
  const headers = opts.headers || {};
  const token = localStorage.getItem('token');
  if (token) headers['Authorization'] = 'Bearer ' + token;
  if (opts.body && !(opts.body instanceof FormData)) {
    headers['Content-Type'] = 'application/json';
  }
  const res = await fetch(API + path, Object.assign({}, opts, { headers }));
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    if (res.status === 401) {
      logout();
      throw new Error(data.error || '登录已过期');
    }
    throw new Error(data.error || '请求失败');
  }
  return data;
}

function toast(msg, type = '') {
  let wrap = document.querySelector('.toast-wrap');
  if (!wrap) { wrap = document.createElement('div'); wrap.className = 'toast-wrap'; document.body.appendChild(wrap); }
  const t = document.createElement('div');
  t.className = 'toast ' + type;
  t.textContent = msg;
  wrap.appendChild(t);
  setTimeout(() => { t.remove(); }, 2600);
}

function logout() {
  localStorage.removeItem('token');
  localStorage.removeItem('role');
  location.href = '/index.html';
}

function el(tag, attrs = {}, children = []) {
  const node = document.createElement(tag);
  for (const k in attrs) {
    if (k === 'class') node.className = attrs[k];
    else if (k === 'html') node.innerHTML = attrs[k];
    else if (k.startsWith('on')) node.addEventListener(k.slice(2), attrs[k]);
    else node.setAttribute(k, attrs[k]);
  }
  const list = Array.isArray(children) ? children : (children == null ? [] : [children]);
  for (const ch of list) {
    if (ch == null || ch === false) continue;
    if (typeof ch === 'string') node.appendChild(document.createTextNode(ch));
    else node.appendChild(ch);
  }
  return node;
}

function esc(s) {
  return String(s == null ? '' : s).replace(/[&<>"']/g, c => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
  })[c]);
}

async function requireLogin(role) {
  const token = localStorage.getItem('token');
  if (!token) { location.href = '/index.html'; return null; }
  try {
    const me = await api('/me');
    if (role && me.role !== role) { location.href = me.role === 'teacher' ? '/teacher.html' : '/student.html'; return null; }
    return me;
  } catch (e) {
    location.href = '/index.html'; return null;
  }
}

function fmt(t) { return t ? String(t).replace('T', ' ').slice(0, 16) : ''; }

// ---------- 扁平化图标 ----------
const S = 'viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"';
const ICONS = {
  logo: `<svg ${S} width="20" height="20"><path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z"/><path d="M14 3v6h6"/><path d="M8.5 15.5l1.5 1.5 4.5-4.5"/></svg>`,
  pen: `<svg ${S} width="16" height="16"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>`,
  eraser: `<svg ${S} width="16" height="16"><path d="M7 20h14"/><path d="M7 20 3 16l8-8 8 8-7 7Z"/><path d="M11 8l6 6"/></svg>`,
  hand: `<svg ${S} width="16" height="16"><path d="M18 11V6a1.5 1.5 0 0 0-3 0v5"/><path d="M15 10V4.5A1.5 1.5 0 0 0 12 4.5V10"/><path d="M12 10V6a1.5 1.5 0 0 0-3 0v6"/><path d="M9 12V8.5A1.5 1.5 0 0 0 6 8.5V16a6 6 0 0 0 12 0v-3.5a1.5 1.5 0 0 0-3 0"/></svg>`,
  plus: `<svg ${S} width="16" height="16"><path d="M12 5v14M5 12h14"/></svg>`,
  save: `<svg ${S} width="16" height="16"><path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2Z"/><path d="M17 21v-8H7v8M7 3v5h8"/></svg>`,
  check: `<svg ${S} width="16" height="16"><path d="M20 6 9 17l-5-5"/></svg>`,
  paper: `<svg ${S} width="16" height="16"><path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z"/><path d="M14 3v6h6M9 13h6M9 17h6"/></svg>`,
  users: `<svg ${S} width="16" height="16"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/></svg>`,
  user: `<svg ${S} width="16" height="16"><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>`,
  list: `<svg ${S} width="16" height="16"><path d="M9 6h11M9 12h11M9 18h11"/><path d="M4 6h.01M4 12h.01M4 18h.01"/></svg>`,
  grade: `<svg ${S} width="16" height="16"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>`,
  back: `<svg ${S} width="16" height="16"><path d="M19 12H5M12 19l-7-7 7-7"/></svg>`,
  prev: `<svg ${S} width="16" height="16"><path d="M15 18l-6-6 6-6"/></svg>`,
  next: `<svg ${S} width="16" height="16"><path d="M9 18l6-6-6-6"/></svg>`,
  fit: `<svg ${S} width="16" height="16"><path d="M8 3H5a2 2 0 0 0-2 2v3M21 8V5a2 2 0 0 0-2-2h-3M3 16v3a2 2 0 0 0 2 2h3M16 21h3a2 2 0 0 0 2-2v-3"/></svg>`,
  zoomIn: `<svg ${S} width="16" height="16"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4.3-4.3M11 8v6M8 11h6"/></svg>`,
  zoomOut: `<svg ${S} width="16" height="16"><circle cx="11" cy="11" r="7"/><path d="M21 21l-4.3-4.3M8 11h6"/></svg>`,
  draft: `<svg ${S} width="16" height="16"><rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18M3 15h18M9 3v18M15 3v18"/></svg>`,
  trash: `<svg ${S} width="14" height="14"><path d="M3 6h18M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/><path d="M10 11v6M14 11v6"/></svg>`,
  upload: `<svg ${S} width="16" height="16"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M7 8l5-5 5 5M12 3v12"/></svg>`,
  logout: `<svg ${S} width="16" height="16"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9"/></svg>`,
  lock: `<svg ${S} width="16" height="16"><rect x="3" y="11" width="18" height="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>`,
  download: `<svg ${S} width="16" height="16"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M7 10l5 5 5-5M12 15V3"/></svg>`,
};
function ic(name) { return ICONS[name] || ''; }
// 返回扁平图标节点（用于 el() 拼接）
function ico(name) {
  const n = document.createElement('span');
  n.className = 'ic';
  n.innerHTML = ic(name);
  return n;
}
// 用 SVG 图标填充所有 data-ico 占位
function hydrateIcons() {
  document.querySelectorAll('[data-ico]').forEach(n => { n.innerHTML = ic(n.dataset.ico); });
}
// 解析后端返回的图片列表（兼容旧版单值）
function parseImgList(v) {
  if (Array.isArray(v)) return (v || []).filter(Boolean);
  if (typeof v === 'string' && v.trim().startsWith('[')) {
    try { return (JSON.parse(v) || []).filter(Boolean); } catch (e) { return v ? [v] : []; }
  }
  return v ? [v] : [];
}