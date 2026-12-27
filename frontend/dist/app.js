/* ============================================================
   文件检索工具 · FileScope 前端逻辑
   纯原生 JS，通过 Wails 绑定 window.go.main.App 调用 Go 后端
   ============================================================ */
(function () {
  'use strict';

  // ---------------- 图标 ----------------

  const ICONS = {
    search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/>',
    folder: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>',
    folderOpen: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v1H3z"/><path d="M3 10h18l-1.6 8.2a2 2 0 0 1-2 1.8H6.6a2 2 0 0 1-2-1.8z"/>',
    drive: '<rect x="3" y="5" width="18" height="6.5" rx="2"/><rect x="3" y="12.5" width="18" height="6.5" rx="2"/><path d="M7 8.2h.01M7 15.8h.01"/>',
    plus: '<path d="M12 5v14M5 12h14"/>',
    refresh: '<path d="M20.5 12a8.5 8.5 0 1 1-2.5-6"/><path d="M20.5 4v5h-5"/>',
    trash: '<path d="M4 7h16"/><path d="M9 7V4.5h6V7"/><path d="M6.5 7l.9 12.5h9.2L17.5 7"/><path d="M10 11v5M14 11v5"/>',
    locate: '<circle cx="12" cy="12" r="5.5"/><path d="M12 2.5V5M12 19v2.5M2.5 12H5M19 12h2.5"/><circle cx="12" cy="12" r="1" fill="currentColor" stroke="none"/>',
    open: '<path d="M14 4h6v6"/><path d="M20 4 11 13"/><path d="M18 13.5V19a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 4 19V8a1.5 1.5 0 0 1 1.5-1.5H11"/>',
    copy: '<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v1"/>',
    chevronRight: '<path d="m9 5 7 7-7 7"/>',
    arrowUp: '<path d="M12 19V5M5 12l7-7 7 7"/>',
    clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3.2 2"/>',
    layers: '<path d="m12 3-9 4.8 9 4.8 9-4.8z"/><path d="m3 12.2 9 4.8 9-4.8"/><path d="m3 16.8 9 4.8 9-4.8"/>',
    file: '<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5"/>',
    files: '<path d="M15 3H9a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2V8z"/><path d="M15 3v5h5"/><path d="M5 7v12.5A1.5 1.5 0 0 0 6.5 21H15"/>',
    activity: '<path d="M3 12h4l2.5-7 4.5 14 2.5-7H21"/>',
    database: '<ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v6c0 1.7 3.6 3 8 3s8-1.3 8-3V5"/><path d="M4 11v6c0 1.7 3.6 3 8 3s8-1.3 8-3v-6"/>',
    alert: '<circle cx="12" cy="12" r="9"/><path d="M12 7.5v5.5M12 16.5h.01"/>',
    check: '<path d="m5 12.5 4.5 4.5L19 7.5"/>',
    radar: '<circle cx="12" cy="12" r="8.5"/><circle cx="12" cy="12" r="4.5"/><path d="M12 12 18.2 7.6"/><circle cx="12" cy="12" r="1.2" fill="currentColor" stroke="none"/>',
    tag: '<path d="M20.5 13.5 13.5 20.5a2 2 0 0 1-2.8 0L3 12.8V3h9.8l7.7 7.7a2 2 0 0 1 0 2.8z"/><circle cx="7.8" cy="7.8" r="1.2" fill="currentColor" stroke="none"/>',
    tagPlus: '<path d="M20.5 13.5 13.5 20.5a2 2 0 0 1-2.8 0L3 12.8V3h9.8l7.7 7.7a2 2 0 0 1 0 2.8z"/><path d="M7.5 8.5h4.6M9.8 6.2v4.6"/>',
    sliders: '<path d="M4 6h10M18 6h2M4 12h2M10 12h10M4 18h7M15 18h5"/><circle cx="16" cy="6" r="2"/><circle cx="8" cy="12" r="2"/><circle cx="13" cy="18" r="2"/>'
  };

  function icon(name, cls) {
    const paths = ICONS[name] || ICONS.file;
    return '<svg class="ico-svg ' + (cls || '') + '" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' + paths + '</svg>';
  }

  // ---------------- 工具函数 ----------------

  const $ = function (id) { return document.getElementById(id); };

  function esc(s) {
    return String(s == null ? '' : s).replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  }

  function clamp(v, a, b) { return Math.min(b, Math.max(a, v)); }

  function splitSize(bytes) {
    let b = Number(bytes) || 0;
    if (b < 0) b = 0;
    if (b < 1024) return { num: String(Math.round(b)), unit: 'B' };
    const units = ['KB', 'MB', 'GB', 'TB', 'PB'];
    let v = b;
    let i = -1;
    do { v /= 1024; i += 1; } while (v >= 1024 && i < units.length - 1);
    const digits = v >= 100 ? 0 : v >= 10 ? 1 : 2;
    return { num: v.toFixed(digits), unit: units[i] };
  }

  function fmtSize(bytes) {
    const p = splitSize(bytes);
    return p.num + ' ' + p.unit;
  }

  function sizeSmallHTML(bytes) {
    const p = splitSize(bytes);
    return esc(p.num) + '<small>' + esc(p.unit) + '</small>';
  }

  function bigSizeHTML(bytes) {
    const p = splitSize(bytes);
    return '<span class="num">' + esc(p.num) + '</span><span class="unit">' + esc(p.unit) + '</span>';
  }

  function fmtCount(n) {
    const v = Number(n) || 0;
    return v.toLocaleString('zh-CN');
  }

  function pad2(n) { return n < 10 ? '0' + n : String(n); }

  function fmtDate(ms) {
    if (!ms) return '—';
    const d = new Date(Number(ms));
    if (isNaN(d.getTime())) return '—';
    return d.getFullYear() + '-' + pad2(d.getMonth() + 1) + '-' + pad2(d.getDate()) + ' ' + pad2(d.getHours()) + ':' + pad2(d.getMinutes());
  }

  function fmtClock(ms) {
    if (!ms) return '';
    const d = new Date(Number(ms));
    return pad2(d.getHours()) + ':' + pad2(d.getMinutes()) + ':' + pad2(d.getSeconds());
  }

  function fmtActivityTime(ms) {
    if (!ms) return '';
    const d = new Date(Number(ms));
    const now = new Date();
    if (d.toDateString() === now.toDateString()) return fmtClock(ms);
    return pad2(d.getMonth() + 1) + '-' + pad2(d.getDate()) + ' ' + pad2(d.getHours()) + ':' + pad2(d.getMinutes());
  }

  function parentOf(p) {
    if (!p) return '';
    const s = String(p).replace(/[\\/]+$/, '');
    if (!s || s.length <= 1) return p;
    const i = Math.max(s.lastIndexOf('\\'), s.lastIndexOf('/'));
    if (i < 0) return '';
    if (i === 2 && s[1] === ':') return s.slice(0, 3);
    return s.slice(0, i);
  }

  function shortenPath(p, max) {
    const s = String(p || '');
    if (s.length <= max) return s;
    return s.slice(0, 22) + '…' + s.slice(-(max - 23));
  }

  function pathsRelated(a, b) {
    if (!a || !b) return true;
    const norm = function (s) { return String(s).replace(/[\\/]+$/, '').toLowerCase(); };
    const x = norm(a);
    const y = norm(b);
    if (x === y) return true;
    return y.indexOf(x + '\\') === 0 || y.indexOf(x + '/') === 0 || x.indexOf(y + '\\') === 0 || x.indexOf(y + '/') === 0;
  }

  function highlightName(name, q) {
    if (!q) return esc(name);
    const lower = name.toLowerCase();
    const ql = q.toLowerCase();
    let idx = lower.indexOf(ql);
    if (idx < 0) return esc(name);
    let out = '';
    let i = 0;
    while (idx >= 0) {
      out += esc(name.slice(i, idx)) + '<mark>' + esc(name.slice(idx, idx + q.length)) + '</mark>';
      i = idx + q.length;
      idx = lower.indexOf(ql, i);
    }
    out += esc(name.slice(i));
    return out;
  }

  const EXT_CATS = {};
  (function buildCategories() {
    const map = {
      doc: ['doc', 'docx', 'pdf', 'txt', 'md', 'markdown', 'rtf', 'xls', 'xlsx', 'ppt', 'pptx', 'csv', 'wps', 'odt', 'ods'],
      img: ['jpg', 'jpeg', 'png', 'gif', 'webp', 'bmp', 'svg', 'ico', 'tif', 'tiff', 'heic', 'psd', 'raw', 'ai'],
      vid: ['mp4', 'mkv', 'avi', 'mov', 'wmv', 'flv', 'webm', 'm4v', 'ts', 'mpg', 'mpeg', 'rmvb', '3gp'],
      aud: ['mp3', 'wav', 'flac', 'aac', 'ogg', 'm4a', 'wma', 'ape'],
      zip: ['zip', 'rar', '7z', 'tar', 'gz', 'bz2', 'xz', 'iso', 'cab'],
      code: ['js', 'ts', 'jsx', 'tsx', 'vue', 'go', 'java', 'py', 'c', 'cpp', 'h', 'hpp', 'cs', 'rs', 'php', 'html', 'htm', 'css', 'scss', 'less', 'json', 'xml', 'yaml', 'yml', 'sql', 'sh', 'bat', 'ps1', 'toml', 'ini']
    };
    Object.keys(map).forEach(function (cat) {
      map[cat].forEach(function (ext) { EXT_CATS[ext] = cat; });
    });
  })();

  function fileCategory(ext) {
    return EXT_CATS[String(ext || '').toLowerCase()] || 'other';
  }

  function sortFilesList(files, mode) {
    const list = (files || []).slice();
    if (mode === 'name') {
      list.sort(function (a, b) { return String(a.name).localeCompare(String(b.name), 'zh-CN', { numeric: true, sensitivity: 'base' }); });
    } else if (mode === 'mtime') {
      list.sort(function (a, b) { return (b.mtime || 0) - (a.mtime || 0) || (b.size || 0) - (a.size || 0); });
    } else {
      list.sort(function (a, b) { return (b.size || 0) - (a.size || 0) || String(a.name).localeCompare(String(b.name), 'zh-CN'); });
    }
    return list;
  }

  function sortDirsList(dirs) {
    return (dirs || []).slice().sort(function (a, b) {
      return (b.size || 0) - (a.size || 0) || String(a.name).localeCompare(String(b.name), 'zh-CN');
    });
  }

  // ---------------- 状态 ----------------

  const state = {
    info: null,
    roots: [],
    currentRootId: null,
    currentPath: '',
    listing: null,
    loadingDir: false,
    sortingFiles: 'size',
    view: 'empty', // empty | dir | search | category
    search: {
      input: '',
      query: '',
      scope: 'root', // root | dir | all
      kind: 'all',   // all | dir | file
      sort: 'size',  // size | name | mtime
      result: null,
      loading: false,
      seq: 0
    },
    tree: {
      key: '',
      expanded: {},
      children: {}
    },
    fileView: {
      path: '',
      name: '',
      crumbs: [],
      dir: null,
      files: [],
      total: 0,
      truncated: false,
      loading: false,
      error: ''
    },
    fileSeq: 0,
    category: {
      list: [],
      selectedId: null,
      detail: null,
      loadingList: false,
      loadingDetail: false,
      detailSeq: 0,
      query: '',
      refreshingId: null
    },
    activities: [],
    unread: 0,
    drawerOpen: false,
    adding: false
  };

  let dirReqSeq = 0;
  let dirIncrementalSeq = 0;
  let locateSeq = 0;
  const treePending = {};
  let searchTimer = null;
  let searchRefreshTimer = null;
  let dirRefreshTimer = null;
  let rootsTimer = null;
  let rootsRefreshing = false;
  let rootsQueued = false;
  let changeToastEl = null;
  let changeToastTimer = null;
  let changeToastAccum = { count: 0, delta: 0 };
  let categoryRefreshTimer = null;
  let categoryPickerTarget = null;
  let contextMenuTarget = null;

  // ---------------- Wails 调用 ----------------

  function waitForWails() {
    return new Promise(function (resolve) {
      let tries = 0;
      (function check() {
        if (window.go && window.go.main && window.go.main.App) { resolve(true); return; }
        tries += 1;
        if (tries > 400) { resolve(false); return; }
        setTimeout(check, 25);
      })();
    });
  }

  let wailsReadyPromise = null;
  function wailsReady() {
    if (!wailsReadyPromise) wailsReadyPromise = waitForWails();
    return wailsReadyPromise;
  }

  function normalizeErr(e) {
    if (!e) return '操作失败';
    let s = e.message || String(e);
    s = s.replace(/^Error:\s*/i, '');
    return s || '操作失败';
  }

  async function api(name) {
    const args = Array.prototype.slice.call(arguments, 1);
    await wailsReady();
    const app = window.go && window.go.main && window.go.main.App;
    const fn = app && app[name];
    if (!fn) throw new Error('后端接口不可用：' + name);
    try {
      return await fn.apply(app, args);
    } catch (e) {
      throw new Error(normalizeErr(e));
    }
  }

  function onEvent(name, handler) {
    const rt = window.runtime;
    if (rt && typeof rt.EventsOn === 'function') {
      try { rt.EventsOn(name, handler); } catch (e) { /* ignore */ }
    }
  }

  // ---------------- 通用 UI ----------------

  function toast(msg, type, ms) {
    const stack = $('toastStack');
    if (!stack) return;
    const el = document.createElement('div');
    el.className = 'toast' + (type === 'error' ? ' error' : '');
    el.innerHTML = '<span class="toast-ico">' + icon(type === 'error' ? 'alert' : 'check') + '</span><span class="toast-msg">' + esc(msg) + '</span>';
    stack.appendChild(el);
    const ttl = typeof ms === 'number' ? ms : 3200;
    setTimeout(function () {
      el.classList.add('hide');
      setTimeout(function () { if (el.parentNode) el.parentNode.removeChild(el); }, 220);
    }, ttl);
    while (stack.children.length > 4) stack.removeChild(stack.firstElementChild);
  }

  function showChangeToast() {
    const stack = $('toastStack');
    if (!stack) return;
    if (changeToastEl && changeToastEl.parentNode) {
      changeToastEl.parentNode.removeChild(changeToastEl);
    }
    clearTimeout(changeToastTimer);
    const a = changeToastAccum;
    const delta = a.delta || 0;
    let deltaText = '';
    if (delta > 0) deltaText = ' · 大小 +' + fmtSize(delta);
    else if (delta < 0) deltaText = ' · 大小 −' + fmtSize(-delta);
    const el = document.createElement('div');
    el.className = 'toast';
    el.innerHTML = '<span class="toast-ico">' + icon('activity') + '</span><span class="toast-msg">已同步 ' + fmtCount(a.count) + ' 项变更' + esc(deltaText) + '</span><button class="toast-action">查看动态</button>';
    el.querySelector('.toast-action').onclick = function () {
      if (el.parentNode) el.parentNode.removeChild(el);
      changeToastEl = null;
      clearTimeout(changeToastTimer);
      changeToastAccum = { count: 0, delta: 0 };
      openDrawer();
    };
    stack.appendChild(el);
    changeToastEl = el;
    changeToastTimer = setTimeout(function () {
      if (el.parentNode) el.parentNode.removeChild(el);
      if (changeToastEl === el) changeToastEl = null;
      changeToastAccum = { count: 0, delta: 0 };
    }, 4200);
  }

  function closeModal() {
    const mask = $('modalMask');
    mask.hidden = true;
    $('modal').innerHTML = '';
    mask.onclick = null;
  }

  // ---------------- 数据辅助 ----------------

  function findRoot(id) {
    for (let i = 0; i < state.roots.length; i += 1) {
      if (state.roots[i].id === id) return state.roots[i];
    }
    return null;
  }

  function currentRoot() {
    return state.currentRootId != null ? findRoot(state.currentRootId) : null;
  }

  function updateRootFromView(rv) {
    if (!rv || rv.id == null) return;
    const existing = findRoot(rv.id);
    if (existing) Object.assign(existing, rv);
    else state.roots.push(rv);
  }

  function applyRoots(roots) {
    if (!Array.isArray(roots)) return;
    const list = $('rootList');
    let sameList = false;
    if (list) {
      const items = list.querySelectorAll('.root-item');
      sameList = items.length === roots.length && roots.every(function (r, i) {
        return Number(items[i].dataset.rootId) === r.id;
      });
    }
    state.roots = roots;
    if (state.currentRootId != null && !findRoot(state.currentRootId)) {
      state.currentRootId = null;
      state.currentPath = '';
      state.listing = null;
      if (state.view !== 'search') state.view = 'empty';
      sameList = false;
    }
    if (sameList) patchRootsListDOM();
    else renderRoots();
    renderSideFoot();
    renderWatchPill();
    renderScanBanner();
  }

  // 根目录列表数据变化时只改对应文字/状态，避免监听事件导致侧栏节点重绘。
  function patchRootsListDOM() {
    state.roots.forEach(function (r) {
      const item = document.querySelector('#rootList .root-item[data-root-id="' + r.id + '"]');
      if (!item) return;
      const sizeEl = item.querySelector('.root-size');
      const sizeText = fmtSize(r.totalSize);
      if (sizeEl && sizeEl.textContent !== sizeText) sizeEl.textContent = sizeText;
      const filesEl = item.querySelector('.root-files');
      const filesText = fmtCount(r.totalFiles) + ' 个文件';
      if (filesEl && filesEl.textContent !== filesText) filesEl.textContent = filesText;
      patchRootScanDOM(r);
    });
  }

  async function refreshRoots() {
    if (rootsRefreshing) { rootsQueued = true; return; }
    rootsRefreshing = true;
    try {
      const roots = await api('ListRoots');
      applyRoots(roots || []);
    } catch (e) { /* ignore transient */ } finally {
      rootsRefreshing = false;
      if (rootsQueued) { rootsQueued = false; refreshRoots(); }
    }
  }

  function refreshRootsDebounced(delay) {
    clearTimeout(rootsTimer);
    rootsTimer = setTimeout(function () { rootsTimer = null; refreshRoots(); }, typeof delay === 'number' ? delay : 160);
  }

  // ---------------- 渲染：侧栏 ----------------

  function rootStatusHTML(r) {
    if (r.scanning) return '<span class="status-dot scan"></span><span class="status-text">扫描中</span>';
    if (r.missing) return '<span class="status-dot missing"></span><span class="status-text">不可用</span>';
    if (r.watching) return '<span class="status-dot"></span><span class="status-text">实时监听</span>';
    return '<span class="status-dot off"></span><span class="status-text">未监听</span>';
  }

  function renderRoots() {
    const list = $('rootList');
    if (!list) return;
    const countEl = $('rootCount');
    if (countEl) countEl.textContent = String(state.roots.length);
    if (!state.roots.length) {
      list.innerHTML = '<div class="root-empty-side">还没有添加检索目录<br><span>点击下方按钮选择文件夹</span></div>';
      return;
    }
    list.innerHTML = state.roots.map(function (r) {
      const active = r.id === state.currentRootId && state.view !== 'category' ? ' active' : '';
      const progress = r.scanning ? '<div class="root-progress"><i></i></div>' : '';
      const spinning = r.scanning ? ' spin' : '';
      return '<div class="root-item' + active + '" data-root-id="' + r.id + '" title="' + esc(r.path) + '">' +
        '<div class="root-top">' +
          '<div class="root-glyph">' + icon('drive') + '</div>' +
          '<div class="root-info">' +
            '<span class="root-name">' + esc(r.name) + '</span>' +
            '<div class="root-path">' + esc(r.path) + '</div>' +
          '</div>' +
          '<div class="root-actions">' +
            '<button class="root-act" data-act="rescan" title="重新扫描">' + icon('refresh', spinning) + '</button>' +
            '<button class="root-act danger" data-act="remove" title="移除目录">' + icon('trash') + '</button>' +
          '</div>' +
        '</div>' +
        '<div class="root-meta">' +
          '<span class="root-size">' + esc(fmtSize(r.totalSize)) + '</span>' +
          '<span class="root-files">' + fmtCount(r.totalFiles) + ' 个文件</span>' +
          '<span class="root-status">' + rootStatusHTML(r) + '</span>' +
        '</div>' +
        progress +
      '</div>';
    }).join('');
  }

  function patchRootScanDOM(r) {
    const item = document.querySelector('.root-item[data-root-id="' + r.id + '"]');
    if (!item) return;
    const st = item.querySelector('.root-status');
    if (st) st.innerHTML = rootStatusHTML(r);
    let bar = item.querySelector('.root-progress');
    if (r.scanning && !bar) {
      bar = document.createElement('div');
      bar.className = 'root-progress';
      bar.innerHTML = '<i></i>';
      item.appendChild(bar);
    } else if (!r.scanning && bar) {
      bar.remove();
    }
    const iconEl = item.querySelector('.root-act[data-act="rescan"] .ico-svg');
    if (iconEl) iconEl.classList.toggle('spin', !!r.scanning);
  }

  function renderSideFoot() {
    const el = $('sideFoot');
    if (!el) return;
    const totalSize = state.roots.reduce(function (a, r) { return a + (r.totalSize || 0); }, 0);
    const totalFiles = state.roots.reduce(function (a, r) { return a + (r.totalFiles || 0); }, 0);
    const watching = state.roots.filter(function (r) { return r.watching && !r.missing; }).length;
    const dataDir = state.info && state.info.dataDir ? state.info.dataDir : '';
    if (el.dataset.sideSig === dataDir) {
      const strongs = el.querySelectorAll('.side-foot-row > strong');
      if (strongs.length >= 3) {
        const vals = [watching + ' / ' + state.roots.length, fmtSize(totalSize), fmtCount(totalFiles)];
        for (let i = 0; i < 3; i += 1) {
          if (strongs[i].textContent !== vals[i]) strongs[i].textContent = vals[i];
        }
        return;
      }
    }
    let html = '<div class="side-foot-row"><span>监听目录</span><strong>' + watching + ' / ' + state.roots.length + '</strong></div>' +
      '<div class="side-foot-row"><span>监听目录总大小</span><strong>' + esc(fmtSize(totalSize)) + '</strong></div>' +
      '<div class="side-foot-row"><span>已监听文件</span><strong>' + fmtCount(totalFiles) + '</strong></div>';
    if (dataDir) {
      html += '<div class="side-foot-row"><span>本地数据目录</span><button class="link-btn" id="btnOpenData">打开</button></div>' +
        '<div class="data-dir" id="dataDirText" title="' + esc(dataDir) + '">' + esc(dataDir) + '</div>';
    }
    el.dataset.sideSig = dataDir;
    el.innerHTML = html;
    const openBtn = $('btnOpenData');
    if (openBtn) openBtn.onclick = function () { api('OpenDataDir').catch(function (e) { toast(normalizeErr(e), 'error'); }); };
    const dirText = $('dataDirText');
    if (dirText) dirText.onclick = function () { api('OpenDataDir').catch(function () {}); };
  }

  function renderWatchPill() {
    const pill = $('watchPill');
    const txt = $('watchText');
    if (!pill || !txt) return;
    const scanning = state.roots.filter(function (r) { return r.scanning; }).length;
    const watching = state.roots.filter(function (r) { return r.watching && !r.missing; }).length;
    pill.classList.remove('idle', 'busy');
    if (!state.roots.length) {
      pill.classList.add('idle');
      txt.textContent = '监听待命';
    } else if (watching > 0 && scanning === 0) {
      txt.textContent = watching + ' 个目录监听中';
    } else if (watching > 0 && scanning > 0) {
      txt.textContent = '监听中 · ' + scanning + ' 个扫描';
    } else if (scanning > 0) {
      pill.classList.add('busy');
      txt.textContent = '正在建立索引…';
    } else {
      pill.classList.add('idle');
      txt.textContent = '未在监听';
    }
  }

  function scanStatsText(s) {
    return '已扫描 ' + fmtCount(s.dirs) + ' 个目录 · ' + fmtCount(s.files) + ' 个文件 · ' + fmtSize(s.bytes);
  }

  function renderScanBanner() {
    const el = $('scanBanner');
    if (!el) return;
    const scanningRoots = state.roots.filter(function (r) { return r.scanning; });
    if (!scanningRoots.length) {
      el.hidden = true;
      el.innerHTML = '';
      return;
    }
    el.hidden = false;
    el.innerHTML = scanningRoots.map(function (r) {
      const cur = r.scanCurrent ? '<span class="scan-current" title="' + esc(r.scanCurrent) + '">' + esc(shortenPath(r.scanCurrent, 72)) + '</span>' : '';
      return '<div class="scan-line"><span class="spinner"></span><strong>' + esc(r.name) + '</strong><span>正在扫描</span>' +
        '<span class="scan-nums">' + fmtCount(r.scanDirs || 0) + ' 目录 · ' + fmtCount(r.scanFiles || 0) + ' 文件 · ' + fmtSize(r.scanBytes || 0) + '</span>' + cur + '</div>';
    }).join('');
  }

  function updateBadge() {
    const badge = $('activityBadge');
    if (!badge) return;
    if (state.unread > 0) {
      badge.hidden = false;
      badge.textContent = state.unread > 99 ? '99+' : String(state.unread);
    } else {
      badge.hidden = true;
    }
  }

  // ---------------- 渲染：内容区 ----------------

  function loadingShellHTML() {
    return '<div class="loading-shell">' +
      '<div class="skeleton" style="height:40px;width:62%;margin-bottom:16px"></div>' +
      '<div class="summary-grid">' +
        '<div class="skeleton" style="height:118px"></div><div class="skeleton" style="height:118px"></div><div class="skeleton" style="height:118px"></div><div class="skeleton" style="height:118px"></div>' +
      '</div>' +
      '<div class="skeleton" style="height:48px;margin-bottom:8px"></div>' +
      '<div class="skeleton" style="height:60px;margin-bottom:8px"></div>' +
      '<div class="skeleton" style="height:60px;margin-bottom:16px"></div>' +
      '<div class="skeleton" style="height:48px"></div>' +
    '</div>';
  }

  function emptyArt() {
    return '<svg viewBox="0 0 220 220" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">' +
      '<defs>' +
        '<linearGradient id="ea-folder" x1="40" y1="70" x2="160" y2="170" gradientUnits="userSpaceOnUse"><stop stop-color="#14b8a6"/><stop offset="1" stop-color="#0f766e"/></linearGradient>' +
        '<linearGradient id="ea-front" x1="30" y1="96" x2="180" y2="180" gradientUnits="userSpaceOnUse"><stop stop-color="#2dd4bf"/><stop offset="1" stop-color="#0d9488"/></linearGradient>' +
        '<radialGradient id="ea-glow" cx="0.5" cy="0.5" r="0.5"><stop stop-color="#99f6e4" stop-opacity=".55"/><stop offset="1" stop-color="#99f6e4" stop-opacity="0"/></radialGradient>' +
        '<filter id="ea-shadow" x="20" y="40" width="190" height="160" filterUnits="userSpaceOnUse"><feDropShadow dx="0" dy="10" stdDeviation="9" flood-color="#0f766e" flood-opacity=".22"/></filter>' +
      '</defs>' +
      '<circle cx="110" cy="108" r="92" fill="url(#ea-glow)"/>' +
      '<circle cx="110" cy="108" r="82" stroke="#14b8a6" stroke-opacity=".18" stroke-dasharray="3 7"/>' +
      '<circle cx="110" cy="108" r="64" stroke="#14b8a6" stroke-opacity=".13"/>' +
      '<g filter="url(#ea-shadow)">' +
        '<rect x="46" y="58" width="86" height="38" rx="10" fill="#0f766e"/>' +
        '<rect x="40" y="74" width="124" height="86" rx="14" fill="url(#ea-folder)"/>' +
        '<rect x="40" y="86" width="124" height="74" rx="14" fill="url(#ea-front)"/>' +
        '<rect x="56" y="100" width="62" height="7" rx="3.5" fill="#ffffff" fill-opacity=".62"/>' +
        '<rect x="56" y="116" width="88" height="7" rx="3.5" fill="#ffffff" fill-opacity=".36"/>' +
        '<rect x="56" y="132" width="46" height="7" rx="3.5" fill="#ffffff" fill-opacity=".24"/>' +
      '</g>' +
      '<g filter="url(#ea-shadow)">' +
        '<circle cx="150" cy="142" r="28" fill="#ffffff" fill-opacity=".96"/>' +
        '<circle cx="150" cy="142" r="24" stroke="#0f766e" stroke-width="5"/>' +
        '<path d="M168 160l16 16" stroke="#0f766e" stroke-width="8" stroke-linecap="round"/>' +
        '<path d="M140 142h20M150 132v20" stroke="#14b8a6" stroke-width="3.4" stroke-linecap="round"/>' +
      '</g>' +
      '<g fill="#0f766e"><circle cx="178" cy="66" r="4" fill-opacity=".18"/><circle cx="34" cy="150" r="5" fill-opacity=".12"/><circle cx="188" cy="96" r="2.6" fill-opacity=".28"/></g>' +
    '</svg>';
  }

  function renderEmpty(errorMsg) {
    state.view = 'empty';
    state.listing = null;
    const errHTML = errorMsg ? '<div class="empty-error">' + esc(errorMsg) + '</div>' : '';
    $('content').innerHTML = '<div class="empty">' +
      '<div class="empty-art">' + emptyArt() + '</div>' +
      '<h1>看清每一层目录的真实占用</h1>' +
      '<p>添加一个目录，工具会逐层缓存每个文件夹的大小与文件数量；<br>一旦目录发生变更，立即捕获并自底向上更新统计。</p>' +
      errHTML +
      '<div class="empty-actions"><button class="primary-btn" id="btnEmptyAdd">' + icon('plus') + '选择文件夹并开始</button></div>' +
      '<div class="feature-row">' +
        '<div class="feature-chip">' + icon('layers') + '逐层下钻 · 大小占比</div>' +
        '<div class="feature-chip">' + icon('search') + '本地缓存 · 毫秒检索</div>' +
        '<div class="feature-chip">' + icon('activity') + '实时监听 · 增量统计</div>' +
        '<div class="feature-chip">' + icon('database') + 'SQLite · 本地存储</div>' +
      '</div>' +
    '</div>';
    const btn = $('btnEmptyAdd');
    if (btn) btn.onclick = onAddRoot;
  }

  function scanningPlaceholderHTML(l) {
    const r = l.root || {};
    return '<div class="scanning-view">' +
      '<div class="radar-art"><span></span><span></span><span></span><div class="radar-core">' + icon('radar') + '</div></div>' +
      '<h2>正在建立「' + esc(r.name || '') + '」的目录索引</h2>' +
      '<p>首次扫描会逐层统计每个文件夹的体积并缓存到本地；完成后即可逐层下钻，并实时监听之后的变更。</p>' +
      '<div class="scan-stats" id="scanPlaceholderStats"><span class="spinner"></span><span>' + scanStatsText({ dirs: r.scanDirs || 0, files: r.scanFiles || 0, bytes: r.scanBytes || 0 }) + '</span></div>' +
      '<div class="scan-current-line" id="scanPlaceholderCurrent">' + esc(r.scanCurrent || '请稍候…') + '</div>' +
    '</div>';
  }

  function updateScanningView(s) {
    const stats = $('scanPlaceholderStats');
    if (!stats) return;
    const l = state.listing;
    if (!l || !l.root || l.root.id !== s.rootId) return;
    stats.innerHTML = '<span class="spinner"></span><span>' + scanStatsText(s) + '</span>';
    const cur = $('scanPlaceholderCurrent');
    if (cur) cur.textContent = s.current || '请稍候…';
  }

  function samePath(a, b) {
    return String(a || '').toLowerCase() === String(b || '').toLowerCase();
  }

  function samePathPrefix(full, base) {
    if (!full || !base) return false;
    if (samePath(full, base)) return true;
    if (full.length <= base.length) return false;
    if (!samePath(full.slice(0, base.length), base)) return false;
    const ch = full.charAt(base.length);
    return ch === '\\' || ch === '/';
  }

  function joinChildPath(base, seg) {
    if (!base) return seg;
    if (/[\\/]$/.test(base)) return base + seg;
    const sep = base.indexOf('\\') >= 0 ? '\\' : '/';
    return base + sep + seg;
  }

  // 根据当前页面目录的面包屑，推导任意目标目录的完整路径链。
  function crumbsForPath(path, name) {
    const l = state.listing;
    if (!l) return [];
    const base = (l.breadcrumbs && l.breadcrumbs.length) ? l.breadcrumbs : [];
    const target = path || '';
    if (!target) return base;
    for (let i = 0; i < base.length; i += 1) {
      if (samePath(base[i].path, target)) return base.slice(0, i + 1);
    }
    const root = l.root || {};
    const rootPath = root.path || (base[0] && base[0].path) || '';
    if (rootPath && target.length > rootPath.length && samePathPrefix(target, rootPath)) {
      const out = base.length && samePath(base[0].path, rootPath)
        ? [{ name: base[0].name, path: base[0].path }]
        : [{ name: root.name || rootPath, path: rootPath }];
      const rest = target.slice(rootPath.length).replace(/^[\\/]+/, '');
      let cur = rootPath;
      rest.split(/[\\/]+/).forEach(function (seg) {
        cur = joinChildPath(cur, seg);
        out.push({ name: seg, path: cur });
      });
      if (out.length > 1 && name) out[out.length - 1].name = name;
      return out;
    }
    return base;
  }

  function activeCrumbs() {
    const l = state.listing;
    if (!l) return [];
    const fv = state.fileView;
    if (fv && fv.path) {
      if (fv.crumbs && fv.crumbs.length) return fv.crumbs;
      return crumbsForPath(fv.path, fv.name);
    }
    return l.breadcrumbs || [];
  }

  function renderCrumbs(crumbs, root) {
    const list = crumbs || [];
    const pagePath = (state.listing && state.listing.dir && state.listing.dir.path) || state.currentPath || '';
    return list.map(function (c, i) {
      const last = i === list.length - 1;
      const label = i === 0 && root && root.name ? root.name : c.name;
      const sep = i > 0 ? '<span class="crumb-sep">' + icon('chevronRight') + '</span>' : '';
      const isPage = samePath(c.path, pagePath);
      const tip = c.path + (isPage ? '（当前页面目录）' : '（点击在子目录树中定位）');
      return sep + '<button type="button" class="crumb' + (last ? ' current' : '') + '" data-crumb="' + esc(c.path) + '" data-crumb-name="' + esc(label) + '" title="' + esc(tip) + '"' + (last ? ' aria-current="true"' : '') + '>' + esc(label) + '</button>';
    }).join('');
  }

  function updateCrumbsDOM() {
    const el = document.querySelector('.crumbs');
    if (!el || !state.listing) return;
    el.innerHTML = renderCrumbs(activeCrumbs(), state.listing.root || {});
  }

  function emptyPanel(icoName, text) {
    return '<div class="empty-panel">' + icon(icoName) + '<div>' + esc(text) + '</div></div>';
  }

  function treeKeyOf(rootId, path) {
    return String(rootId) + '|' + String(path || '').toLowerCase();
  }

  function treeChildrenHTML(entry) {
    let inner;
    if (!entry || (entry.loading && !entry.loaded)) {
      inner = '<div class="tree-status"><span class="spinner"></span>正在加载子目录…</div>';
    } else if (entry.error && !entry.loaded) {
      inner = '<div class="tree-status error">' + esc(entry.error) + '</div>';
    } else if (entry.items && entry.items.length) {
      inner = entry.items.map(function (d) { return renderTreeNode(d, false); }).join('');
      if (entry.truncated) {
        inner += '<div class="tree-status">仅显示占用最大的 ' + entry.items.length + ' 个（共 ' + fmtCount(entry.total) + ' 个）</div>';
      }
    } else if (entry.error) {
      inner = '<div class="tree-status error">' + esc(entry.error) + '</div>';
    } else {
      inner = '<div class="tree-status">没有子目录</div>';
    }
    return inner;
  }

  function renderTreeNode(d, isRoot) {
    const tree = state.tree;
    const expanded = !!tree.expanded[d.path];
    const selected = !isRoot && !!(state.fileView && state.fileView.path && samePath(state.fileView.path, d.path));
    const hasChildren = (Number(d.dirCount) || 0) > 0;
    let toggle;
    if (hasChildren) {
      toggle = '<button class="tree-toggle' + (expanded ? ' open' : '') + '" data-action="tree-toggle" data-tree-path="' + esc(d.path) + '" title="' + (expanded ? '收起子目录' : '展开子目录') + '" aria-label="' + (expanded ? '收起子目录' : '展开子目录') + '" aria-expanded="' + (expanded ? 'true' : 'false') + '">' + icon('chevronRight') + '</button>';
    } else {
      toggle = '<span class="tree-toggle leaf" aria-hidden="true">' + icon('chevronRight') + '</span>';
    }
    let html = '<div class="tree-node' + (isRoot ? ' tree-root' : '') + '">' +
      '<div class="tree-row' + (selected ? ' selected' : '') + '" data-dir-path="' + esc(d.path) + '" title="' + esc(d.path) + '"' + (selected ? ' aria-current="true"' : '') + '>' +
        toggle +
        '<span class="tree-folder">' + icon(expanded ? 'folderOpen' : 'folder') + '</span>' +
        '<span class="tree-name">' + esc(d.name) + '</span>' +
        '<span class="tree-size">' + sizeSmallHTML(d.size) + '</span>' +
        '<span class="tree-count">' + fmtCount(d.fileCount) + ' 文件</span>' +
        '<button class="row-locate row-add-cat" data-action="add-cat-row" title="加入分类">' + icon('tagPlus') + '</button>' +
        '<button class="row-locate" data-action="locate-dir" title="在资源管理器中打开">' + icon('locate') + '</button>' +
      '</div>';
    if (expanded) {
      html += '<div class="tree-children">' + treeChildrenHTML(tree.children[d.path]) + '</div>';
    }
    html += '</div>';
    return html;
  }

  function treeRootPath() {
    const l = state.listing;
    if (!l || !l.exists) return '';
    return (l.dir && l.dir.path) || state.currentPath || '';
  }

  function syncRootTreeChildren() {
    const l = state.listing;
    const rootPath = treeRootPath();
    if (!rootPath) return;
    const items = sortDirsList(l.dirs || []);
    state.tree.children[rootPath] = {
      loading: false,
      loaded: true,
      items: items,
      total: l.dirsTotal || items.length,
      truncated: !!l.dirsTruncated,
      error: ''
    };
  }

  function renderTreeNodesHTML() {
    const l = state.listing;
    if (!l || !l.exists) return '';
    const rootPath = treeRootPath();
    const rootDir = Object.assign({}, l.dir || {}, {
      path: rootPath,
      name: (l.dir && l.dir.name) || (l.root && l.root.name) || rootPath
    });
    return renderTreeNode(rootDir, true);
  }

  function revealSelectedTreeRow() {
    const el = $('dirTreeBody');
    if (!el) return;
    const row = el.querySelector('.tree-row.selected');
    if (!row) return;
    const box = el.getBoundingClientRect();
    const rect = row.getBoundingClientRect();
    const pad = 8;
    if (rect.top < box.top + pad) {
      el.scrollTop -= (box.top + pad - rect.top);
    } else if (rect.bottom > box.bottom - pad) {
      el.scrollTop += (rect.bottom - (box.bottom - pad));
    }
  }

  function updateTreeDOM(reveal) {
    const el = $('dirTreeBody');
    if (!el) return;
    const prevTop = el.scrollTop;
    el.innerHTML = renderTreeNodesHTML();
    el.scrollTop = prevTop;
    if (reveal) revealSelectedTreeRow();
  }

  function pruneTreeState() {
    const tree = state.tree;
    const listing = state.listing;
    if (!listing || !listing.exists) return;
    const valid = {};
    const rootPath = (listing.dir && listing.dir.path) || state.currentPath || '';
    if (rootPath) valid[rootPath] = true;
    const queue = [];
    (listing.dirs || []).forEach(function (d) {
      if (!valid[d.path]) { valid[d.path] = true; queue.push(d.path); }
    });
    while (queue.length) {
      const p = queue.shift();
      const entry = tree.children[p];
      if (entry && entry.loaded && entry.items) {
        entry.items.forEach(function (c) {
          if (!valid[c.path]) { valid[c.path] = true; queue.push(c.path); }
        });
      }
    }
    Object.keys(tree.expanded).forEach(function (p) { if (!valid[p]) delete tree.expanded[p]; });
    Object.keys(tree.children).forEach(function (p) { if (!valid[p]) delete tree.children[p]; });
  }

  async function loadTreeChildren(path, opts) {
    opts = opts || {};
    const tree = state.tree;
    const key = tree.key;
    const rootId = state.currentRootId;
    if (!path || rootId == null || !key) return;
    const pendingKey = key + '\u0001' + String(path).toLowerCase();
    const prev = tree.children[path] || null;
    if (prev && prev.loading) {
      const inflight = treePending[pendingKey];
      if (inflight) {
        try { await inflight; } catch (e) { /* 错误已在加载任务内处理 */ }
      }
      return;
    }
    tree.children[path] = Object.assign(
      { loading: true, loaded: false, items: [], total: 0, truncated: false, error: '' },
      prev || {},
      { loading: true, error: '' }
    );
    if (!opts.noRender && !opts.silent) updateTreeDOM();
    const job = (async function () {
      try {
        const listing = await api('GetDirectory', rootId, path);
        if (state.tree.key !== key) return;
        if (!listing || listing.exists === false) throw new Error('该目录已不存在');
        const items = sortDirsList(listing.dirs || []);
        state.tree.children[path] = {
          loading: false,
          loaded: true,
          items: items,
          total: listing.dirsTotal || items.length,
          truncated: !!listing.dirsTruncated,
          error: ''
        };
        pruneTreeState();
        if (!opts.noRender) updateTreeDOM();
      } catch (e) {
        if (state.tree.key !== key) return;
        const msg = normalizeErr(e);
        const cur = state.tree.children[path] || null;
        if (cur && cur.loaded && cur.items && cur.items.length) {
          state.tree.children[path] = Object.assign({}, cur, { loading: false });
        } else {
          state.tree.children[path] = { loading: false, loaded: false, items: [], total: 0, truncated: false, error: msg };
        }
        pruneTreeState();
        if (!opts.noRender) updateTreeDOM();
        if (!opts.silent && !opts.noRender && !/已不存在/.test(msg)) toast(msg, 'error');
      }
    })();
    treePending[pendingKey] = job;
    try {
      await job;
    } finally {
      if (treePending[pendingKey] === job) delete treePending[pendingKey];
    }
  }

  // 展开目标目录的祖先节点，使目标节点在树中可见；返回是否可继续定位。
  async function ensureTreeAncestors(targetPath) {
    const l = state.listing;
    if (!l || !l.exists) return false;
    const key = state.tree.key;
    const pagePath = (l.dir && l.dir.path) || state.currentPath || '';
    const crumbs = crumbsForPath(targetPath);
    if (!crumbs.length) return false;
    let pageIdx = -1;
    for (let i = 0; i < crumbs.length; i += 1) {
      if (samePath(crumbs[i].path, pagePath)) { pageIdx = i; break; }
    }
    if (pageIdx < 0 || !samePath(crumbs[crumbs.length - 1].path, targetPath)) return false;
    const targetIdx = crumbs.length - 1;
    // 根节点必须展开且已加载，定位目标节点时先确保根节点可见。
    const rootExpandedBefore = !!state.tree.expanded[pagePath];
    state.tree.expanded[pagePath] = true;
    let rootEntry = state.tree.children[pagePath];
    if (!rootEntry || !rootEntry.loaded || rootEntry.error) {
      await loadTreeChildren(pagePath, { silent: false });
      if (state.tree.key !== key) return false;
      rootEntry = state.tree.children[pagePath];
      const firstPath = crumbs[pageIdx + 1].path;
      if (!rootEntry || !rootEntry.loaded || !(rootEntry.items || []).some(function (d) { return samePath(d.path, firstPath); })) {
        if (!rootEntry || !rootEntry.error) {
          await loadTreeChildren(pagePath, { silent: true });
          if (state.tree.key !== key) return false;
          rootEntry = state.tree.children[pagePath];
        }
        if (!rootEntry || !rootEntry.loaded || !(rootEntry.items || []).some(function (d) { return samePath(d.path, firstPath); })) {
          updateTreeDOM();
          return false;
        }
      }
      updateTreeDOM();
    } else if (!rootExpandedBefore) {
      updateTreeDOM();
    }
    for (let i = pageIdx + 1; i < targetIdx; i += 1) {
      if (state.tree.key !== key) return false;
      const p = crumbs[i].path;
      const nextPath = crumbs[i + 1].path;
      state.tree.expanded[p] = true;
      let entry = state.tree.children[p];
      if (!entry || !entry.loaded || entry.error) {
        await loadTreeChildren(p, { silent: false });
        if (state.tree.key !== key) return false;
        entry = state.tree.children[p];
      }
      let hasNext = !!(entry && entry.loaded && (entry.items || []).some(function (d) { return samePath(d.path, nextPath); }));
      if (entry && entry.loaded && !hasNext) {
        await loadTreeChildren(p, { silent: true });
        if (state.tree.key !== key) return false;
        entry = state.tree.children[p];
        hasNext = !!(entry && entry.loaded && (entry.items || []).some(function (d) { return samePath(d.path, nextPath); }));
      }
      updateTreeDOM();
      if (!hasNext) return false;
    }
    return true;
  }

  function refreshExpandedTreeNodes(opts) {
    opts = opts || {};
    const tree = state.tree;
    const tasks = [];
    Object.keys(tree.expanded).forEach(function (path) {
      if (opts.skipRoot && samePath(path, treeRootPath())) return;
      tasks.push(loadTreeChildren(path, { force: true, silent: true, noRender: !!opts.noRender }));
    });
    return Promise.all(tasks);
  }

  function toggleTreePath(path) {
    const tree = state.tree;
    if (!path) return;
    if (tree.expanded[path]) {
      delete tree.expanded[path];
      updateTreeDOM();
      return;
    }
    tree.expanded[path] = true;
    const cached = tree.children[path];
    if (cached && cached.loaded) {
      updateTreeDOM();
      loadTreeChildren(path, { force: true, silent: true });
    } else {
      loadTreeChildren(path, { force: true, silent: false });
    }
  }

  function renderFileRow(f) {
    const cat = fileCategory(f.ext);
    const badge = (f.ext || 'file').slice(0, 4).toUpperCase();
    return '<div class="file-row" data-file-path="' + esc(f.path) + '" title="' + esc(f.path) + '">' +
      '<div class="file-badge cat-' + cat + '">' + esc(badge) + '</div>' +
      '<div class="file-main">' +
        '<div class="file-name">' + esc(f.name) + '</div>' +
        '<div class="file-mtime">' + esc(fmtDate(f.mtime)) + '</div>' +
      '</div>' +
      '<div class="file-size">' + sizeSmallHTML(f.size) + '</div>' +
      '<div class="file-actions">' +
        '<button class="row-locate row-add-cat" data-action="add-cat-file" title="加入分类">' + icon('tagPlus') + '</button>' +
        '<button class="row-locate" data-action="open-file" title="用默认程序打开">' + icon('open') + '</button>' +
        '<button class="row-locate" data-action="locate-file" title="在资源管理器中定位">' + icon('locate') + '</button>' +
      '</div>' +
    '</div>';
  }

  function resetFileSelection() {
    state.fileSeq += 1;
    state.fileView = { path: '', name: '', crumbs: [], dir: null, files: [], total: 0, truncated: false, loading: false, error: '' };
  }

  function clearTreeSelection() {
    locateSeq += 1;
    if (!state.fileView.path) return;
    resetFileSelection();
    updateCrumbsDOM();
    updateTreeDOM();
    updateFilePanelDOM(true);
  }

  function filePanelHTML(l) {
    const dir = l.dir || {};
    const fv = state.fileView || { path: '' };
    const selected = !!fv.path;
    const files = sortFilesList(selected ? (fv.files || []) : (l.files || []), state.sortingFiles);
    const loading = selected && fv.loading && !(fv.files && fv.files.length);
    const err = selected ? (fv.error || '') : '';
    const truncated = selected ? !!fv.truncated : !!l.filesTruncated;
    let count = Number(dir.directFiles) || 0;
    if (selected) {
      if (fv.dir && fv.dir.directFiles != null) count = Number(fv.dir.directFiles) || 0;
      else count = Number(fv.total) || (fv.files ? fv.files.length : 0);
    }
    const countText = loading ? '…' : fmtCount(count);
    const scopeChip = selected
      ? '<button class="scope-chip" data-action="clear-tree-selection" title="返回当前目录文件：' + esc(dir.name || '') + '"><span class="scope-ico">' + icon('folderOpen') + '</span><span class="scope-label">' + esc(fv.name || '') + '</span><span class="scope-x" aria-hidden="true">×</span></button>'
      : '';
    let body;
    if (loading) {
      body = '<div class="empty-panel"><span class="spinner"></span><div>正在加载文件列表…</div></div>';
    } else if (err) {
      body = '<div class="empty-panel error">' + icon('alert') + '<div>' + esc(err) + '</div></div>';
    } else if (files.length) {
      body = '<div class="list-scroll">' + files.map(renderFileRow).join('') + '</div>';
    } else {
      body = emptyPanel('file', selected ? '「' + (fv.name || '') + '」下没有直接文件' : '这个目录下没有直接文件');
    }
    let note = '';
    if (truncated && !loading && !err) {
      note = '<div class="panel-note">' + (selected ? '该目录文件较多，仅展示其中 ' : '当前目录文件较多，仅展示其中 ') + files.length + ' 个（共 ' + fmtCount(count) + ' 个），可在顶部搜索快速定位</div>';
    }
    return '<div class="panel-head">' +
        '<h2 class="panel-title">' + icon('file') + '文件</h2>' +
        '<span class="panel-count">' + countText + '</span>' +
        scopeChip +
        '<div class="panel-tools"><span>排序</span><select class="mini-select" id="fileSort" aria-label="文件排序">' +
          '<option value="size"' + (state.sortingFiles === 'size' ? ' selected' : '') + '>大小优先</option>' +
          '<option value="name"' + (state.sortingFiles === 'name' ? ' selected' : '') + '>名称</option>' +
          '<option value="mtime"' + (state.sortingFiles === 'mtime' ? ' selected' : '') + '>修改时间</option>' +
        '</select></div>' +
      '</div>' + body + note;
  }

  function normPathKey(p) {
    return String(p || '').replace(/[\\/]+$/, '').toLowerCase();
  }

  function elementFromHTML(html) {
    const tpl = document.createElement('template');
    tpl.innerHTML = String(html).trim();
    return tpl.content.firstElementChild;
  }

  function treeEntryByPath(path) {
    if (state.tree.children[path]) return state.tree.children[path];
    const keys = Object.keys(state.tree.children);
    for (let i = 0; i < keys.length; i += 1) {
      if (samePath(keys[i], path)) return state.tree.children[keys[i]];
    }
    return null;
  }

  function findTreeRowByPath(body, path) {
    if (!body) return null;
    const rows = body.querySelectorAll('.tree-row');
    for (let i = 0; i < rows.length; i += 1) {
      if (samePath(rows[i].dataset.dirPath || '', path)) return rows[i];
    }
    return null;
  }

  function collectTreeDirMap() {
    const map = {};
    const l = state.listing;
    if (!l) return map;
    const rootPath = treeRootPath();
    if (rootPath && l.dir) {
      map[normPathKey(rootPath)] = Object.assign({}, l.dir, {
        path: rootPath,
        name: l.dir.name || (l.root && l.root.name) || rootPath
      });
    }
    const visited = {};
    const walk = function (entry) {
      if (!entry || !entry.loaded || !entry.items) return;
      entry.items.forEach(function (d) {
        const k = normPathKey(d.path);
        if (visited[k]) return;
        visited[k] = true;
        map[k] = d;
        walk(treeEntryByPath(d.path));
      });
    };
    const keys = Object.keys(state.tree.children);
    for (let i = 0; i < keys.length; i += 1) {
      if (samePath(keys[i], rootPath)) walk(state.tree.children[keys[i]]);
    }
    return map;
  }

  function patchSummaryDOM() {
    const l = state.listing;
    const grid = document.querySelector('#content .dir-view > .summary-grid');
    if (!l || !l.exists || !grid) return;
    // 直接替换统计区外层，避免在 .summary-grid 内再嵌套一层同名容器导致网格布局失效。
    grid.outerHTML = summaryGridHTML(l);
  }

  function patchTreeMetaDOM() {
    const l = state.listing;
    if (!l || !l.exists) return;
    const dir = l.dir || {};
    const cnt = $('treeDirCount');
    if (cnt) cnt.textContent = fmtCount(dir.directDirs);
    const panel = document.querySelector('#content .tree-panel');
    if (!panel) return;
    let note = $('treeTruncNote');
    if (l.dirsTruncated) {
      const text = '子目录较多，仅显示占用最大的 ' + (l.dirs ? l.dirs.length : 0) + ' 个（共 ' + fmtCount(dir.directDirs) + ' 个）';
      if (!note) {
        note = document.createElement('div');
        note.className = 'panel-note';
        note.id = 'treeTruncNote';
        panel.appendChild(note);
      }
      if (note.textContent !== text) note.textContent = text;
    } else if (note) {
      note.remove();
    }
  }

  // 只更新目录树中已有节点的数据；仅当某个已展开节点的子目录结构变化时才局部重建该节点的子树。
  function patchTreeDOM() {
    const body = $('dirTreeBody');
    if (!body || !state.listing || !state.listing.exists) return;
    const map = collectTreeDirMap();
    const rows = body.querySelectorAll('.tree-row');
    for (let i = 0; i < rows.length; i += 1) {
      const row = rows[i];
      const d = map[normPathKey(row.dataset.dirPath || '')];
      if (!d) continue;
      const sizeEl = row.querySelector('.tree-size');
      const sizeHtml = sizeSmallHTML(d.size);
      if (sizeEl && sizeEl.innerHTML !== sizeHtml) sizeEl.innerHTML = sizeHtml;
      const countEl = row.querySelector('.tree-count');
      const countText = fmtCount(d.fileCount) + ' 文件';
      if (countEl && countEl.textContent !== countText) countEl.textContent = countText;
    }
    const tree = state.tree;
    const rootPath = treeRootPath();
    const parents = [rootPath].concat(Object.keys(tree.expanded).filter(function (p) { return !samePath(p, rootPath); }));
    for (let i = 0; i < parents.length; i += 1) {
      const p = parents[i];
      if (!samePath(p, rootPath) && !tree.expanded[p]) continue;
      const row = findTreeRowByPath(body, p);
      if (!row || !row.parentElement) continue;
      const node = row.parentElement;
      const d = map[normPathKey(p)];
      const hasChildren = !!(d && Number(d.dirCount) > 0);
      const toggle = row.querySelector('.tree-toggle');
      const renderedHasChildren = !!(toggle && !toggle.classList.contains('leaf'));
      if (hasChildren !== renderedHasChildren) {
        updateTreeDOM();
        return;
      }
      const entry = treeEntryByPath(p);
      if (!entry || !entry.loaded || !entry.items) continue;
      let childrenEl = null;
      for (let c = 0; c < node.children.length; c += 1) {
        if (node.children[c].classList && node.children[c].classList.contains('tree-children')) {
          childrenEl = node.children[c];
          break;
        }
      }
      if (!childrenEl) {
        const expanded = !!tree.expanded[p];
        if (expanded) { updateTreeDOM(); return; }
        continue;
      }
      const expected = entry.items.map(function (it) { return normPathKey(it.path); });
      const actualNodes = [];
      for (let c = 0; c < childrenEl.children.length; c += 1) {
        if (childrenEl.children[c].classList && childrenEl.children[c].classList.contains('tree-node')) {
          actualNodes.push(childrenEl.children[c]);
        }
      }
      const actual = actualNodes.map(function (n) {
        for (let j = 0; j < n.children.length; j += 1) {
          if (n.children[j].classList && n.children[j].classList.contains('tree-row')) {
            return normPathKey(n.children[j].dataset.dirPath || '');
          }
        }
        return '';
      });
      const sameStructure = actual.length === expected.length && actual.every(function (v, idx) { return v === expected[idx]; });
      if (!sameStructure) childrenEl.innerHTML = treeChildrenHTML(entry);
    }
  }

  function patchFileRowElement(row, f) {
    if (!row || !f) return;
    const nameEl = row.querySelector('.file-name');
    if (nameEl && nameEl.textContent !== f.name) nameEl.textContent = f.name;
    const mtimeEl = row.querySelector('.file-mtime');
    const mtimeText = fmtDate(f.mtime);
    if (mtimeEl && mtimeEl.textContent !== mtimeText) mtimeEl.textContent = mtimeText;
    const sizeEl = row.querySelector('.file-size');
    const sizeHtml = sizeSmallHTML(f.size);
    if (sizeEl && sizeEl.innerHTML !== sizeHtml) sizeEl.innerHTML = sizeHtml;
  }

  // 右侧文件列表只做增量更新：复用已有行节点，只改数量、大小、时间及增删变化。
  function patchFilePanelDOM() {
    const panel = $('filePanel');
    const l = state.listing;
    if (!panel || !l || !l.exists) return;
    const fv = state.fileView || {};
    const selected = !!fv.path;
    const files = sortFilesList(selected ? (fv.files || []) : (l.files || []), state.sortingFiles);
    const loading = selected && fv.loading && !(fv.files && fv.files.length);
    const err = selected ? (fv.error || '') : '';
    const truncated = selected ? !!fv.truncated : !!l.filesTruncated;
    let count = Number((l.dir || {}).directFiles) || 0;
    if (selected) {
      if (fv.dir && fv.dir.directFiles != null) count = Number(fv.dir.directFiles) || 0;
      else count = Number(fv.total) || files.length;
    }
    const listEl = panel.querySelector('.list-scroll');
    if (loading || err || !files.length || !listEl) {
      const nextHtml = filePanelHTML(l);
      if (panel.innerHTML !== nextHtml) panel.innerHTML = nextHtml;
      return;
    }
    const countEl = panel.querySelector('.panel-head .panel-count');
    if (countEl) countEl.textContent = fmtCount(count);
    const existing = new Map();
    for (let i = 0; i < listEl.children.length; i += 1) {
      const el = listEl.children[i];
      if (el.classList && el.classList.contains('file-row')) {
        existing.set(normPathKey(el.dataset.filePath || ''), el);
      }
    }
    const ordered = [];
    files.forEach(function (f) {
      const k = normPathKey(f.path);
      let row = existing.get(k);
      if (row) {
        existing.delete(k);
        patchFileRowElement(row, f);
      } else {
        row = elementFromHTML(renderFileRow(f));
      }
      ordered.push(row);
    });
    existing.forEach(function (el) { el.remove(); });
    for (let i = 0; i < ordered.length; i += 1) {
      const cur = listEl.children[i];
      if (cur !== ordered[i]) listEl.insertBefore(ordered[i], cur || null);
    }
    const noteText = truncated
      ? (selected ? '该目录文件较多，仅展示其中 ' : '当前目录文件较多，仅展示其中 ') + files.length + ' 个（共 ' + fmtCount(count) + ' 个），可在顶部搜索快速定位'
      : '';
    let noteEl = panel.querySelector('.panel-note');
    if (noteText) {
      if (!noteEl) {
        noteEl = document.createElement('div');
        noteEl.className = 'panel-note';
        panel.appendChild(noteEl);
      }
      if (noteEl.textContent !== noteText) noteEl.textContent = noteText;
    } else if (noteEl) {
      noteEl.remove();
    }
  }

  function patchDirViewIncrementalDOM() {
    patchSummaryDOM();
    patchTreeDOM();
    patchTreeMetaDOM();
    patchFilePanelDOM();
  }

  async function refreshDirIncremental() {
    if (state.view !== 'dir' || state.currentRootId == null) return false;
    if (!state.listing || !state.listing.exists) return false;
    const rootId = state.currentRootId;
    const path = state.currentPath || (state.listing.dir && state.listing.dir.path) || '';
    if (!path) return false;
    const seq = ++dirIncrementalSeq;
    const treeKey = state.tree.key;
    const filePath = (state.fileView && state.fileView.path) || '';
    const fileListingPromise = filePath
      ? api('GetDirectory', rootId, filePath).then(function (v) { return { ok: true, value: v }; }, function (e) { return { ok: false, error: e }; })
      : Promise.resolve(null);
    try {
      const listing = await api('GetDirectory', rootId, path);
      if (seq !== dirIncrementalSeq || state.view !== 'dir' || state.currentRootId !== rootId || state.tree.key !== treeKey) return false;
      if (!listing || listing.exists === false) return false;
      state.listing = listing;
      state.currentPath = (listing.dir && listing.dir.path) || path;
      if (listing.root && listing.root.id != null) updateRootFromView(listing.root);
      syncRootTreeChildren();
      pruneTreeState();
      await refreshExpandedTreeNodes({ noRender: true, skipRoot: true });
      const fileRes = await fileListingPromise;
      if (seq !== dirIncrementalSeq || state.view !== 'dir' || state.currentRootId !== rootId || state.tree.key !== treeKey) return false;
      if (fileRes && filePath && state.fileView && samePath(state.fileView.path, filePath)) {
        if (!fileRes.ok) {
          state.fileView.loading = false;
          state.fileView.error = normalizeErr(fileRes.error);
        } else if (fileRes.value && fileRes.value.exists !== false) {
          const fl = fileRes.value;
          const prevCrumbs = state.fileView.crumbs || [];
          state.fileView.dir = fl.dir || null;
          state.fileView.files = fl.files || [];
          state.fileView.total = fl.filesTotal != null ? fl.filesTotal : state.fileView.files.length;
          state.fileView.truncated = !!fl.filesTruncated;
          state.fileView.crumbs = fl.breadcrumbs && fl.breadcrumbs.length ? fl.breadcrumbs : prevCrumbs;
          state.fileView.name = (fl.dir && fl.dir.name) || state.fileView.name;
          state.fileView.error = '';
          state.fileView.loading = false;
          const prevChild = treeEntryByPath(filePath);
          if (!prevChild || !prevChild.loaded) {
            const items = sortDirsList(fl.dirs || []);
            state.tree.children[filePath] = {
              loading: false,
              loaded: true,
              items: items,
              total: fl.dirsTotal || items.length,
              truncated: !!fl.dirsTruncated,
              error: ''
            };
            pruneTreeState();
          }
        }
      }
      patchDirViewIncrementalDOM();
      return true;
    } catch (e) {
      return false;
    }
  }

  function updateFilePanelDOM(resetScroll) {
    const el = $('filePanel');
    if (!el || !state.listing || !state.listing.exists) return;
    const prevList = el.querySelector('.list-scroll');
    const prevTop = prevList ? prevList.scrollTop : 0;
    el.innerHTML = filePanelHTML(state.listing);
    if (!resetScroll) {
      const nextList = el.querySelector('.list-scroll');
      if (nextList) nextList.scrollTop = prevTop;
    }
  }

  function selectTreeDirectory(path, name) {
    if (!path || state.currentRootId == null) return;
    locateSeq += 1;
    if (samePath(path, treeRootPath())) {
      if (state.fileView.path) clearTreeSelection();
      return;
    }
    if (samePath(state.fileView.path, path)) {
      clearTreeSelection();
      return;
    }
    loadSelectedDirFiles(path, name, { silent: false });
  }

  // 点击面包屑目录名：仅做节点定位联动——展开祖先、在树中选中该节点，并刷新右侧文件列表。
  async function locateTreeDirectory(path, name) {
    if (!path || state.currentRootId == null) return;
    const seq = ++locateSeq;
    const rootId = state.currentRootId;
    const treeKey = state.tree.key;
    await ensureTreeAncestors(path);
    if (seq !== locateSeq || state.currentRootId !== rootId || state.tree.key !== treeKey) return;
    await loadSelectedDirFiles(path, name, { silent: false, reveal: true });
    if (seq !== locateSeq || state.currentRootId !== rootId || state.tree.key !== treeKey) return;
    if (state.view === 'dir') revealSelectedTreeRow();
  }

  async function onCrumbClick(path, name) {
    if (!path || state.currentRootId == null || !state.listing) return;
    const pagePath = (state.listing.dir && state.listing.dir.path) || state.currentPath || '';
    if (samePath(path, pagePath)) {
      if (state.fileView.path) clearTreeSelection();
      return;
    }
    if (samePathPrefix(path, pagePath)) {
      if (state.fileView.path && samePath(state.fileView.path, path)) {
        const seq = ++locateSeq;
        const rootId = state.currentRootId;
        const treeKey = state.tree.key;
        await ensureTreeAncestors(path);
        if (seq !== locateSeq || state.currentRootId !== rootId || state.tree.key !== treeKey) return;
        if (state.view === 'dir') {
          updateCrumbsDOM();
          updateTreeDOM(true);
          revealSelectedTreeRow();
        }
        return;
      }
      await locateTreeDirectory(path, name);
      return;
    }
    // 当前页面目录之上的祖先目录不在本页树范围内：沿用页面导航切换目录，树随新页面目录展开。
    locateSeq += 1;
    loadDirectory(state.currentRootId, path, { silent: false });
  }

  async function loadSelectedDirFiles(path, name, opts) {
    opts = opts || {};
    const seq = ++state.fileSeq;
    const rootId = state.currentRootId;
    const treeKey = state.tree.key;
    if (rootId == null) return;
    const prev = state.fileView;
    const keep = !!opts.silent && samePath(prev.path, path);
    if (!keep) {
      state.fileView = { path: path, name: name || '', crumbs: crumbsForPath(path, name), dir: null, files: [], total: 0, truncated: false, loading: true, error: '' };
      if (state.view === 'dir') {
        updateCrumbsDOM();
        updateTreeDOM(!!opts.reveal);
        updateFilePanelDOM(true);
      }
    } else {
      state.fileView.loading = true;
    }
    try {
      const listing = await api('GetDirectory', rootId, path);
      if (seq !== state.fileSeq) return;
      if (!listing || listing.exists === false) throw new Error('该目录已不存在');
      const prevCrumbs = (state.fileView && state.fileView.crumbs) || crumbsForPath(path, name);
      const crumbs = (listing.breadcrumbs && listing.breadcrumbs.length) ? listing.breadcrumbs : prevCrumbs;
      const fv = {
        path: path,
        name: (listing.dir && listing.dir.name) || name || '',
        crumbs: crumbs,
        dir: listing.dir || null,
        files: listing.files || [],
        total: listing.filesTotal != null ? listing.filesTotal : (listing.files ? listing.files.length : 0),
        truncated: !!listing.filesTruncated,
        loading: false,
        error: ''
      };
      state.fileView = fv;
      if (state.tree.key === treeKey) {
        const prevChild = state.tree.children[path];
        if (!prevChild || !prevChild.loaded) {
          const items = sortDirsList(listing.dirs || []);
          state.tree.children[path] = {
            loading: false,
            loaded: true,
            items: items,
            total: listing.dirsTotal || items.length,
            truncated: !!listing.dirsTruncated,
            error: ''
          };
        }
      }
      if (state.view !== 'dir') return;
      updateCrumbsDOM();
      updateTreeDOM(!!opts.reveal);
      updateFilePanelDOM(!keep);
    } catch (e) {
      if (seq !== state.fileSeq) return;
      const msg = normalizeErr(e);
      if (keep && /已不存在/.test(msg)) {
        resetFileSelection();
        updateCrumbsDOM();
        updateTreeDOM();
        updateFilePanelDOM(true);
        if (state.view === 'dir') toast('所选目录已不存在，已返回当前目录文件', 'error', 3000);
        return;
      }
      if (keep) {
        state.fileView.loading = false;
        return;
      }
      state.fileView = { path: path, name: name || '', crumbs: crumbsForPath(path, name), dir: null, files: [], total: 0, truncated: false, loading: false, error: msg };
      if (state.view === 'dir') {
        updateCrumbsDOM();
        updateTreeDOM(!!opts.reveal);
        updateFilePanelDOM(false);
      }
    }
  }

  function summaryGridHTML(l) {
    const dir = (l && l.dir) || {};
    const ownShare = dir.size > 0 ? clamp((dir.ownSize / dir.size) * 100, 0, 100) : 0;
    return '<div class="summary-grid">' +
        '<div class="stat-card hero">' +
          '<div class="stat-label">' + icon('layers') + '当前目录总大小</div>' +
          '<div class="stat-value">' + bigSizeHTML(dir.size) + '</div>' +
          '<div class="stat-foot">含所有子目录 · 直接文件占 ' + ownShare.toFixed(1) + '%</div>' +
          '<div class="mini-bar"><i style="width:' + ownShare.toFixed(1) + '%"></i></div>' +
        '</div>' +
        '<div class="stat-card">' +
          '<div class="stat-label">' + icon('files') + '文件总数</div>' +
          '<div class="stat-value"><span class="num">' + fmtCount(dir.fileCount) + '</span><span class="unit">个</span></div>' +
          '<div class="stat-foot">当前目录直接文件 ' + fmtCount(dir.directFiles) + ' 个</div>' +
        '</div>' +
        '<div class="stat-card">' +
          '<div class="stat-label">' + icon('folder') + '子目录</div>' +
          '<div class="stat-value"><span class="num">' + fmtCount(dir.dirCount) + '</span><span class="unit">个</span></div>' +
          '<div class="stat-foot">直接子目录 ' + fmtCount(dir.directDirs) + ' 个</div>' +
        '</div>' +
        '<div class="stat-card">' +
          '<div class="stat-label">' + icon('clock') + '最近更新</div>' +
          '<div class="stat-value"><span class="num date-num">' + esc(fmtDate(dir.updatedAt)) + '</span></div>' +
          '<div class="stat-foot">直接文件 ' + fmtCount(dir.directFiles) + ' 个 · ' + esc(fmtSize(dir.ownSize)) + '</div>' +
        '</div>' +
      '</div>';
  }

  function dirViewHTML(l) {
    const dir = l.dir || {};
    const root = l.root || {};
    const upBtn = l.parentPath ? '<button class="btn-soft" data-action="up" title="返回上一级 (Backspace)">' + icon('arrowUp') + '<span>上一级</span></button>' : '';
    const rescanLabel = root.scanning ? '扫描中' : '刷新';
    const rescanIcon = root.scanning ? '<span class="spinner"></span>' : icon('refresh');
    return '<div class="dir-view">' +
      summaryGridHTML(l) +
      '<div class="dir-head">' +
        '<div class="crumbs" aria-label="文件索引路径">' + renderCrumbs(activeCrumbs(), root) + '</div>' +
        '<div class="dir-actions">' +
          upBtn +
          '<button class="btn-soft" data-action="rescan" title="重新扫描当前根目录">' + rescanIcon + '<span>' + rescanLabel + '</span></button>' +
          '<button class="btn-soft" data-action="open-folder" title="在资源管理器中打开当前目录">' + icon('folderOpen') + '<span>打开位置</span></button>' +
          '<button class="btn-soft" data-action="add-cat-current" title="将当前目录加入分类">' + icon('tagPlus') + '<span>加入分类</span></button>' +
          '<button class="btn-soft primary-soft" data-action="copy-path" title="复制当前目录完整路径">' + icon('copy') + '<span>复制路径</span></button>' +
        '</div>' +
      '</div>' +
      '<div class="dir-columns">' +
        '<div class="panel tree-panel">' +
          '<div class="panel-head">' +
            '<h2 class="panel-title">' + icon('folder') + '子目录</h2>' +
            '<span class="panel-count" id="treeDirCount">' + fmtCount(dir.directDirs) + '</span>' +
            '<span class="panel-hint">根节点默认展开 · 点击箭头逐级展开</span>' +
          '</div>' +
          '<div class="dir-tree-scroll" id="dirTreeBody">' + renderTreeNodesHTML() + '</div>' +
          (l.dirsTruncated ? '<div class="panel-note" id="treeTruncNote">子目录较多，仅显示占用最大的 ' + (l.dirs ? l.dirs.length : 0) + ' 个（共 ' + fmtCount(dir.directDirs) + ' 个）</div>' : '') +
        '</div>' +
        '<div class="panel" id="filePanel">' + filePanelHTML(l) + '</div>' +
      '</div>' +
    '</div>';
  }

  function renderContent(opts) {
    opts = opts || {};
    const c = $('content');
    if (!c) return;
    c.classList.remove('content-search', 'content-category');
    const navBtn = $('btnCategories');
    if (navBtn) navBtn.classList.toggle('active', state.view === 'category');
    if (state.view === 'search') {
      c.classList.remove('content-dir');
      renderSearchView({ resetScroll: true });
      return;
    }
    if (state.view === 'category') {
      c.classList.remove('content-dir');
      renderCategoryView();
      return;
    }
    if (state.view === 'dir') {
      if (state.loadingDir && !state.listing) {
        c.classList.remove('content-dir');
        c.innerHTML = loadingShellHTML();
        return;
      }
      if (!state.listing) {
        c.classList.remove('content-dir');
        renderEmpty();
        return;
      }
      const l = state.listing;
      if (!l.exists) {
        c.classList.remove('content-dir');
        c.innerHTML = scanningPlaceholderHTML(l);
        return;
      }
      const prevScroll = c.scrollTop;
      const prevTree = $('dirTreeBody');
      const prevTreeScroll = prevTree ? prevTree.scrollTop : 0;
      const prevListScrolls = Array.prototype.map.call(c.querySelectorAll('.list-scroll'), function (el) { return el.scrollTop; });
      c.classList.add('content-dir');
      c.innerHTML = dirViewHTML(l);
      if (opts.preserveScroll) {
        c.scrollTop = prevScroll;
        const treeEl = $('dirTreeBody');
        if (treeEl) treeEl.scrollTop = prevTreeScroll;
        Array.prototype.forEach.call(c.querySelectorAll('.list-scroll'), function (el, i) {
          el.scrollTop = prevListScrolls[i] || 0;
        });
      }
      return;
    }
    c.classList.remove('content-dir');
    renderEmpty();
  }

  // ---------------- 渲染：搜索 ----------------

  function scopeOptions() {
    const root = currentRoot();
    const opts = [];
    if (root) {
      opts.push({ v: 'root', label: '「' + root.name + '」根目录' });
      opts.push({ v: 'dir', label: '当前目录及子目录' });
    }
    opts.push({ v: 'all', label: '全部检索目录' });
    return opts;
  }

  function renderSearchView(opts) {
    opts = opts || {};
    const c = $('content');
    if (!c) return;
    c.classList.remove('content-dir', 'content-category');
    c.classList.add('content-search');
    const prevScroll = c.scrollTop;
    const prevResultList = c.querySelector('.search-view .list-scroll');
    const prevResultScroll = prevResultList ? prevResultList.scrollTop : 0;
    const root = currentRoot();
    let scope = state.search.scope;
    if (!root) scope = 'all';
    const scopes = scopeOptions();
    if (!scopes.some(function (o) { return o.v === scope; })) scope = root ? 'root' : 'all';
    const q = state.search.query || state.search.input.trim();
    const res = state.search.result;
    const loading = state.search.loading;
    const filters = '<div class="search-filters">' +
      '<span class="filter-label">范围</span><select class="filter-select" id="searchScope" aria-label="检索范围">' +
        scopes.map(function (o) { return '<option value="' + o.v + '"' + (scope === o.v ? ' selected' : '') + '>' + esc(o.label) + '</option>'; }).join('') +
      '</select>' +
      '<span class="filter-label">类型</span><select class="filter-select" id="searchKind" aria-label="结果类型">' +
        '<option value="all"' + (state.search.kind === 'all' ? ' selected' : '') + '>全部</option>' +
        '<option value="dir"' + (state.search.kind === 'dir' ? ' selected' : '') + '>仅文件夹</option>' +
        '<option value="file"' + (state.search.kind === 'file' ? ' selected' : '') + '>仅文件</option>' +
      '</select>' +
      '<span class="filter-label">排序</span><select class="filter-select" id="searchSort" aria-label="结果排序">' +
        '<option value="size"' + (state.search.sort === 'size' ? ' selected' : '') + '>大小优先</option>' +
        '<option value="name"' + (state.search.sort === 'name' ? ' selected' : '') + '>名称</option>' +
        '<option value="mtime"' + (state.search.sort === 'mtime' ? ' selected' : '') + '>最近修改</option>' +
      '</select>' +
    '</div>';

    let body;
    const panelCls = 'panel search-panel';
    if (loading && !res) {
      body = '<div class="' + panelCls + '"><div class="search-empty"><span class="spinner" style="width:22px;height:22px;color:#0d9488"></span><div>正在检索本地缓存…</div></div></div>';
    } else if (!res) {
      body = '<div class="' + panelCls + '"><div class="search-empty">' + icon('search') + '<div>输入关键词开始检索</div></div></div>';
    } else if (!res.items || !res.items.length) {
      body = '<div class="' + panelCls + '"><div class="search-empty">' + icon('search') +
        '<div class="search-empty-title">没有找到匹配「' + esc(q) + '」的结果</div>' +
        '<div class="search-empty-sub">试试更短的关键词，或切换检索范围（当前根目录 / 全部目录）</div></div></div>';
    } else {
      const sortLabel = state.search.sort === 'name' ? '名称' : state.search.sort === 'mtime' ? '最近修改' : '大小';
      body = '<div class="' + panelCls + '">' +
        '<div class="panel-head"><h2 class="panel-title">' + icon('search') + '检索结果</h2>' +
          '<span class="panel-count">' + fmtCount(res.total) + '</span>' +
          '<span class="panel-hint">按' + sortLabel + '排序 · 耗时 ' + res.elapsedMs + ' ms</span>' +
        '</div>' +
        '<div class="list-scroll">' + res.items.map(function (it) { return renderResultRow(it, res.query || q); }).join('') + '</div>' +
        (res.total > res.items.length ? '<div class="panel-note">共找到 ' + fmtCount(res.total) + ' 项，当前显示前 ' + res.items.length + ' 项，可缩小关键词范围查看其余结果</div>' : '') +
      '</div>';
    }

    let meta;
    if (loading) meta = '正在检索本地缓存…';
    else if (res) meta = '找到 ' + fmtCount(res.total) + ' 项 · 耗时 ' + res.elapsedMs + ' ms';
    else meta = '';

    c.innerHTML = '<div class="search-view">' +
      '<div class="search-head">' +
        '<div><h1 class="search-title">搜索 <em>“' + esc(q) + '”</em></h1><div class="search-meta">' + esc(meta) + '</div></div>' +
        filters +
      '</div>' +
      body +
    '</div>';
    if (opts.preserveScroll) {
      c.scrollTop = prevScroll;
      const nextResultList = c.querySelector('.search-view .list-scroll');
      if (nextResultList) nextResultList.scrollTop = prevResultScroll;
    } else {
      c.scrollTop = 0;
    }
  }

  function patchSearchResultsDOM() {
    const c = $('content');
    const res = state.search.result;
    if (!c || !res || !res.items || !res.items.length) return false;
    const view = c.querySelector('.search-view');
    const panel = view && view.querySelector('.search-panel');
    const listEl = panel && panel.querySelector('.list-scroll');
    if (!view || !panel || !listEl) return false;
    const q = res.query || state.search.query || state.search.input.trim();
    const meta = view.querySelector('.search-meta');
    const metaText = '找到 ' + fmtCount(res.total) + ' 项 · 耗时 ' + res.elapsedMs + ' ms';
    if (meta && meta.textContent !== metaText) meta.textContent = metaText;
    const countEl = panel.querySelector('.panel-head .panel-count');
    const countText = fmtCount(res.total);
    if (countEl && countEl.textContent !== countText) countEl.textContent = countText;
    const sortLabel = state.search.sort === 'name' ? '名称' : state.search.sort === 'mtime' ? '最近修改' : '大小';
    const hintEl = panel.querySelector('.panel-hint');
    const hintText = '按' + sortLabel + '排序 · 耗时 ' + res.elapsedMs + ' ms';
    if (hintEl && hintEl.textContent !== hintText) hintEl.textContent = hintText;
    const existing = new Map();
    for (let i = 0; i < listEl.children.length; i += 1) {
      const el = listEl.children[i];
      if (el.classList && el.classList.contains('result-row')) {
        existing.set(String(el.dataset.kind || '') + '|' + normPathKey(el.dataset.path || ''), el);
      }
    }
    const ordered = [];
    res.items.forEach(function (it) {
      const key = String(it.kind || '') + '|' + normPathKey(it.path || '');
      let row = existing.get(key);
      if (row) {
        existing.delete(key);
        const nameEl = row.querySelector('.result-name');
        if (nameEl) {
          const nameHtml = highlightName(it.name, q);
          if (nameEl.innerHTML !== nameHtml) nameEl.innerHTML = nameHtml;
        }
        const pathEl = row.querySelector('.result-path');
        if (pathEl && pathEl.textContent !== (it.dirPath || '')) pathEl.textContent = it.dirPath || '';
        const sizeEl = row.querySelector('.result-size');
        if (sizeEl) {
          const sizeHtml = sizeSmallHTML(it.size);
          if (sizeEl.innerHTML !== sizeHtml) sizeEl.innerHTML = sizeHtml;
        }
        const isDir = it.kind === 'dir';
        const kindEl = row.querySelector('.result-kind');
        const kindText = isDir ? '文件夹 · ' + fmtCount(it.fileCount) + ' 文件' : '文件';
        if (kindEl && kindEl.textContent !== kindText) kindEl.textContent = kindText;
        const mtimeEl = row.querySelector('.result-mtime');
        const mtimeText = fmtDate(it.mtime);
        if (mtimeEl && mtimeEl.textContent !== mtimeText) mtimeEl.textContent = mtimeText;
      } else {
        row = elementFromHTML(renderResultRow(it, q));
      }
      ordered.push(row);
    });
    existing.forEach(function (el) { el.remove(); });
    for (let i = 0; i < ordered.length; i += 1) {
      const cur = listEl.children[i];
      if (cur !== ordered[i]) listEl.insertBefore(ordered[i], cur || null);
    }
    const noteText = res.total > res.items.length
      ? '共找到 ' + fmtCount(res.total) + ' 项，当前显示前 ' + res.items.length + ' 项，可缩小关键词范围查看其余结果'
      : '';
    let noteEl = panel.querySelector('.panel-note');
    if (noteText) {
      if (!noteEl) {
        noteEl = document.createElement('div');
        noteEl.className = 'panel-note';
        panel.appendChild(noteEl);
      }
      if (noteEl.textContent !== noteText) noteEl.textContent = noteText;
    } else if (noteEl) {
      noteEl.remove();
    }
    return true;
  }

  function renderResultRow(it, q) {
    const isDir = it.kind === 'dir';
    const cat = isDir ? 'dir' : fileCategory(it.ext);
    const badge = isDir
      ? '<div class="file-badge cat-dir">' + icon('folder') + '</div>'
      : '<div class="file-badge cat-' + cat + '">' + esc((it.ext || 'file').slice(0, 4).toUpperCase()) + '</div>';
    const kindLabel = isDir ? '文件夹 · ' + fmtCount(it.fileCount) + ' 文件' : '文件';
    const parent = it.dirPath || '';
    return '<div class="result-row" data-action="open-result" data-kind="' + esc(it.kind) + '" data-root-id="' + it.rootId + '" data-path="' + esc(it.path) + '">' +
      badge +
      '<div class="result-main">' +
        '<div class="result-name">' + highlightName(it.name, q) + '</div>' +
        '<div class="result-path" title="' + esc(it.path) + '">' + esc(parent) + '</div>' +
      '</div>' +
      '<div class="result-size">' + sizeSmallHTML(it.size) + '</div>' +
      '<div class="result-meta"><span class="result-kind">' + esc(kindLabel) + '</span><span class="result-mtime">' + esc(fmtDate(it.mtime)) + '</span></div>' +
      '<div class="result-actions">' +
        '<button class="row-locate row-add-cat" data-action="add-cat-result" data-path="' + esc(it.path) + '" data-kind="' + esc(it.kind) + '" title="加入分类">' + icon('tagPlus') + '</button>' +
        '<button class="row-locate" data-action="locate-result" title="在资源管理器中定位">' + icon('locate') + '</button>' +
      '</div>' +
    '</div>';
  }

  // ---------------- 渲染：分类管理 ----------------

  function findCategoryById(id) {
    const list = state.category.list || [];
    for (let i = 0; i < list.length; i += 1) {
      if (list[i].id === id) return list[i];
    }
    return null;
  }

  function selectedCategory() {
    return findCategoryById(state.category.selectedId);
  }

  function categoryItemsFiltered(detail) {
    const items = (detail && detail.items) ? detail.items : [];
    const q = (state.category.query || '').trim().toLowerCase();
    if (!q) return items;
    return items.filter(function (it) {
      return String(it.name || '').toLowerCase().indexOf(q) >= 0 || String(it.path || '').toLowerCase().indexOf(q) >= 0;
    });
  }

  function renderCategoryListHTML() {
    const list = state.category.list || [];
    if (state.category.loadingList && !list.length) {
      return '<div class="cat-list-loading"><span class="spinner"></span>正在加载分类…</div>';
    }
    if (!list.length) {
      return '<div class="empty-panel"><span class="cat-empty-ico">' + icon('tag') + '</span><div>还没有分类<br><span class="cat-empty-sub">点击上方「新建」创建第一个分类</span></div></div>';
    }
    return list.map(function (c) {
      const active = c.id === state.category.selectedId ? ' active' : '';
      const isRefreshing = state.category.refreshingId === c.id;
      const busy = state.category.refreshingId != null;
      return '<div class="cat-row' + active + '" data-cat-id="' + c.id + '" title="' + esc(c.name) + '">' +
        '<span class="cat-row-ico">' + icon('tag') + '</span>' +
        '<div class="cat-row-main"><div class="cat-row-name">' + esc(c.name) + '</div>' +
        '<div class="cat-row-sub">' + fmtCount(c.itemCount || 0) + ' 个条目</div></div>' +
        '<div class="cat-row-actions">' +
          '<button type="button" class="cat-row-refresh" data-action="cat-refresh" data-cat-id="' + c.id + '" title="刷新该分类的目录列表" aria-label="刷新分类「' + esc(c.name) + '」的目录列表"' + (busy ? ' disabled' : '') + '>' + icon('refresh', isRefreshing ? 'spin' : '') + '</button>' +
          '<button type="button" class="cat-row-act" data-action="cat-rename" data-cat-id="' + c.id + '" title="重命名分类" aria-label="重命名分类「' + esc(c.name) + '」"' + (busy ? ' disabled' : '') + '>' + icon('sliders') + '</button>' +
          '<button type="button" class="cat-row-act danger" data-action="cat-delete" data-cat-id="' + c.id + '" title="删除分类（不删除磁盘文件）" aria-label="删除分类「' + esc(c.name) + '」"' + (busy ? ' disabled' : '') + '>' + icon('trash') + '</button>' +
        '</div>' +
      '</div>';
    }).join('');
  }

  function renderCategoryEntryRow(it, q) {
    const isDir = it.itemType === 'dir';
    const name = it.name || '';
    const dot = name.lastIndexOf('.');
    const ext = (!isDir && dot > 0) ? name.slice(dot + 1).toLowerCase() : '';
    const cat = isDir ? 'dir' : fileCategory(ext);
    const badge = isDir
      ? '<div class="file-badge cat-dir">' + icon('folder') + '</div>'
      : '<div class="file-badge cat-' + cat + '">' + esc((ext || 'file').slice(0, 4).toUpperCase()) + '</div>';
    let stateText = isDir ? '目录' : '文件';
    if (!it.exists) stateText = '路径不存在';
    else if (it.error) stateText = it.error;
    const showDate = it.exists && !it.error;
    const metaRight = showDate ? fmtDate(it.mtime) : '';
    const nameHtml = q ? highlightName(name, q) : esc(name);
    const sizeHtml = showDate ? sizeSmallHTML(it.size) : '<span class="cat-entry-size-dim">—</span>';
    return '<div class="cat-entry-row" data-action="cat-entry-open" data-kind="' + esc(it.itemType) + '" data-path="' + esc(it.path) + '" title="' + esc(it.path) + '">' +
      badge +
      '<div class="cat-entry-main">' +
        '<div class="cat-entry-name">' + nameHtml + '</div>' +
        '<div class="cat-entry-path">' + esc(it.path) + '</div>' +
      '</div>' +
      '<div class="cat-entry-size">' + sizeHtml + '</div>' +
      '<div class="cat-entry-meta"><span>' + esc(stateText) + '</span>' + (metaRight ? '<span>' + esc(metaRight) + '</span>' : '') + '</div>' +
      '<div class="cat-entry-actions">' +
        (it.exists ? '<button class="cat-icon-btn" data-action="cat-locate-entry" data-path="' + esc(it.path) + '" title="在资源管理器中定位">' + icon('locate') + '</button>' : '') +
        '<button class="cat-icon-btn danger" data-action="cat-remove-item" data-item-id="' + it.id + '" title="移出分类（不删除磁盘文件）">' + icon('trash') + '</button>' +
      '</div>' +
    '</div>';
  }

  function renderCategoryItemsHTML() {
    const detail = state.category.detail;
    if (!detail) return '';
    const list = categoryItemsFiltered(detail);
    const q = (state.category.query || '').trim();
    if (!list.length) {
      const text = q ? '当前检索条件下没有匹配的目录或文件' : '还没有加入目录或文件，点击上方「添加目录」或「添加文件」';
      return '<div class="empty-panel"><span class="cat-empty-ico">' + icon(q ? 'search' : 'tag') + '</span><div>' + esc(text) + '</div></div>';
    }
    return list.map(function (it) { return renderCategoryEntryRow(it, q); }).join('');
  }

  function catEntriesCountText() {
    const detail = state.category.detail;
    if (!detail) return '';
    const total = (detail.items || []).length;
    const shown = categoryItemsFiltered(detail).length;
    if (shown === total) return '共 ' + fmtCount(total) + ' 项';
    return '显示 ' + fmtCount(shown) + ' / ' + fmtCount(total) + ' 项';
  }

  function renderCategoryDetailInnerHTML() {
    if (state.category.loadingDetail) {
      return '<div class="empty-panel"><span class="spinner"></span><div>正在加载分类内容…</div></div>';
    }
    const cat = selectedCategory();
    const detail = state.category.detail;
    if (!cat || !detail || detail.category.id !== cat.id) {
      if (!(state.category.list || []).length) {
        return '<div class="empty-panel"><span class="cat-empty-ico">' + icon('tag') + '</span><div>还没有分类<br><span class="cat-empty-sub">在左侧新建分类后，可添加文件或目录</span></div></div>';
      }
      return '<div class="empty-panel"><span class="cat-empty-ico">' + icon('tag') + '</span><div>请选择左侧的一个分类</div></div>';
    }
    const items = detail.items || [];
    const hasItems = items.length > 0;
    return '<div class="cat-summary-row">' +
        '<div class="cat-stat"><span>加入条目</span><strong>' + fmtCount(items.length) + '</strong></div>' +
        '<div class="cat-stat"><span>目录</span><strong>' + fmtCount(detail.totalDirs) + '</strong></div>' +
        '<div class="cat-stat"><span>文件</span><strong>' + fmtCount(detail.totalFiles) + '</strong></div>' +
        '<button class="cat-act-btn danger cat-summary-clear" data-action="cat-clear"' + (hasItems ? '' : ' disabled') + '>' + icon('alert') + '<span>全部清理</span></button>' +
      '</div>' +
      '<div class="cat-content-bar">' +
        '<div class="cat-search-wrap">' + icon('search') + '<input id="catSearchInput" type="text" autocomplete="off" spellcheck="false" placeholder="在已加入的目录与文件中检索名称或路径…" value="' + esc(state.category.query || '') + '" aria-label="分类内检索">' +
          (state.category.query ? '<button class="cat-search-clear" data-action="cat-clear-query" title="清除检索" aria-label="清除检索">×</button>' : '') +
        '</div>' +
        '<span class="cat-result-count" id="catResultCount">' + esc(catEntriesCountText()) + '</span>' +
      '</div>' +
      '<div class="cat-entry-scroll" id="catEntries">' + renderCategoryItemsHTML() + '</div>';
  }

  function renderCategoryView() {
    const c = $('content');
    if (!c) return;
    c.classList.add('content-category');
    c.classList.remove('content-dir', 'content-search');
    const list = state.category.list || [];
    c.innerHTML = '<div class="category-view"><div class="category-columns">' +
      '<div class="panel cat-list-panel">' +
        '<div class="panel-head">' +
          '<h2 class="panel-title">' + icon('tag') + '分类</h2>' +
          '<span class="panel-count">' + fmtCount(list.length) + '</span>' +
          '<button class="cat-new-btn" data-action="cat-new" title="新建分类">' + icon('plus') + '<span>新建</span></button>' +
        '</div>' +
        '<div class="cat-list-scroll" id="catList">' + renderCategoryListHTML() + '</div>' +
      '</div>' +
      '<div class="panel cat-detail-panel" id="catDetail">' + renderCategoryDetailInnerHTML() + '</div>' +
    '</div></div>';
  }

  async function refreshCategoryList() {
    const list = await api('ListCategories');
    state.category.list = Array.isArray(list) ? list : [];
    return state.category.list;
  }

  function patchCategoryDetailDOM() {
    const el = $('catDetail');
    if (!el) return;
    const cat = selectedCategory();
    const detail = state.category.detail;
    if (!cat || !detail || detail.category.id !== cat.id) {
      el.innerHTML = renderCategoryDetailInnerHTML();
      return;
    }
    const summary = el.querySelector('.cat-summary-row');
    const entries = $('catEntries');
    if (!summary || !entries) {
      el.innerHTML = renderCategoryDetailInnerHTML();
      return;
    }
    const items = detail.items || [];
    const stats = summary.querySelectorAll('.cat-stat strong');
    if (stats.length >= 3) {
      const vals = [fmtCount(items.length), fmtCount(detail.totalDirs), fmtCount(detail.totalFiles)];
      for (let i = 0; i < 3; i += 1) {
        if (stats[i].textContent !== vals[i]) stats[i].textContent = vals[i];
      }
    }
    const clearBtn = summary.querySelector('.cat-summary-clear');
    if (clearBtn) clearBtn.disabled = items.length === 0;
    const countEl = $('catResultCount');
    if (countEl) countEl.textContent = catEntriesCountText();
    const list = categoryItemsFiltered(detail);
    const rows = entries.querySelectorAll('.cat-entry-row');
    if (!list.length || rows.length !== list.length) {
      entries.innerHTML = renderCategoryItemsHTML();
      return;
    }
    const rowMap = new Map();
    for (let i = 0; i < rows.length; i += 1) {
      rowMap.set(normPathKey(rows[i].dataset.path || ''), rows[i]);
    }
    let structural = false;
    for (let i = 0; i < list.length; i += 1) {
      const row = rowMap.get(normPathKey(list[i].path || ''));
      if (!row) { structural = true; break; }
      const hasLocate = !!row.querySelector('[data-action="cat-locate-entry"]');
      if (hasLocate !== !!list[i].exists) { structural = true; break; }
    }
    if (structural) {
      entries.innerHTML = renderCategoryItemsHTML();
      return;
    }
    const q = (state.category.query || '').trim();
    list.forEach(function (it) {
      const row = rowMap.get(normPathKey(it.path || ''));
      if (!row) return;
      const isDir = it.itemType === 'dir';
      const showDate = it.exists && !it.error;
      const nameEl = row.querySelector('.cat-entry-name');
      const nameHtml = q ? highlightName(it.name || '', q) : esc(it.name || '');
      if (nameEl && nameEl.innerHTML !== nameHtml) nameEl.innerHTML = nameHtml;
      const sizeEl = row.querySelector('.cat-entry-size');
      const sizeHtml = showDate ? sizeSmallHTML(it.size) : '<span class="cat-entry-size-dim">—</span>';
      if (sizeEl && sizeEl.innerHTML !== sizeHtml) sizeEl.innerHTML = sizeHtml;
      const metaEl = row.querySelector('.cat-entry-meta');
      if (metaEl) {
        let stateText = isDir ? '目录' : '文件';
        if (!it.exists) stateText = '路径不存在';
        else if (it.error) stateText = it.error;
        const metaRight = showDate ? fmtDate(it.mtime) : '';
        const metaHtml = '<span>' + esc(stateText) + '</span>' + (metaRight ? '<span>' + esc(metaRight) + '</span>' : '');
        if (metaEl.innerHTML !== metaHtml) metaEl.innerHTML = metaHtml;
      }
    });
  }

  async function loadCategoryDetail(id, opts) {
    opts = opts || {};
    const seq = ++state.category.detailSeq;
    if (!opts.silent) {
      state.category.loadingDetail = true;
      state.category.detail = null;
      if (state.view === 'category') renderContent();
    }
    try {
      const detail = await api('GetCategoryDetail', id);
      if (seq !== state.category.detailSeq || state.category.selectedId !== id) return false;
      state.category.loadingDetail = false;
      state.category.detail = detail || null;
      if (detail && detail.category) {
        for (let i = 0; i < state.category.list.length; i += 1) {
          if (state.category.list[i].id === id) state.category.list[i].itemCount = detail.category.itemCount;
        }
      }
      if (state.view === 'category') {
        if (opts.silent) patchCategoryDetailDOM();
        else renderContent();
      }
      return true;
    } catch (e) {
      if (seq !== state.category.detailSeq || state.category.selectedId !== id) return false;
      state.category.loadingDetail = false;
      if (state.view === 'category') renderContent();
      if (!opts.silent) toast(normalizeErr(e), 'error', 3800);
      return false;
    }
  }

  async function selectCategory(id) {
    if (id == null) return;
    if (id === state.category.selectedId && state.category.detail) return;
    state.category.selectedId = id;
    state.category.query = '';
    state.category.detail = null;
    await loadCategoryDetail(id, {});
  }

  async function openCategoryView() {
    if (state.view === 'category') {
      closeCategoryView();
      return;
    }
    clearSearchInput(true);
    state.view = 'category';
    state.category.query = '';
    state.category.loadingList = true;
    renderRoots();
    renderContent();
    try {
      await refreshCategoryList();
    } catch (e) {
      toast(normalizeErr(e), 'error', 3600);
    }
    state.category.loadingList = false;
    if (!state.category.list.length) {
      state.category.selectedId = null;
      state.category.detail = null;
      state.category.loadingDetail = false;
      renderContent();
      return;
    }
    if (!selectedCategory()) {
      state.category.selectedId = state.category.list[0].id;
      state.category.detail = null;
    }
    if (state.category.detail && state.category.detail.category.id === state.category.selectedId) {
      renderContent();
    } else {
      await loadCategoryDetail(state.category.selectedId, {});
    }
  }

  function closeCategoryView() {
    if (state.currentRootId != null) {
      state.view = 'dir';
      renderRoots();
      if (!state.listing) {
        loadDirectory(state.currentRootId, state.currentPath, { silent: false });
      } else {
        renderContent();
      }
      return;
    }
    state.view = state.roots.length ? 'dir' : 'empty';
    renderRoots();
    renderContent();
    if (state.view === 'dir' && state.roots.length) {
      selectRoot(state.roots[0].id, { clearSearch: true });
    }
  }

  async function refreshCategoryById(id) {
    if (id == null || state.category.refreshingId != null) return;
    const cat = state.category.list.filter(function (c) { return c.id === id; })[0];
    if (!cat) return;
    state.category.refreshingId = id;
    let ok = false;
    try {
      await refreshCategoryList();
      if (!state.category.list.some(function (c) { return c.id === id; })) {
        state.category.refreshingId = null;
        if (state.category.selectedId === id) await reloadSelectedCategory();
        else if (state.view === 'category') renderContent();
        return;
      }
      if (state.category.selectedId !== id) {
        state.category.selectedId = id;
        state.category.query = '';
        state.category.detail = null;
      }
      ok = await loadCategoryDetail(id, {});
    } catch (e) {
      toast(normalizeErr(e), 'error', 3600);
    } finally {
      state.category.refreshingId = null;
      if (state.view === 'category') renderContent();
    }
    if (ok) toast('已刷新分类「' + cat.name + '」的目录列表', 'success', 2200);
  }

  async function reloadSelectedCategory() {
    const prev = state.category.selectedId;
    try {
      await refreshCategoryList();
    } catch (e) {
      toast(normalizeErr(e), 'error', 3600);
      return;
    }
    const still = state.category.list.some(function (c) { return c.id === prev; });
    if (!still) {
      state.category.selectedId = state.category.list.length ? state.category.list[0].id : null;
      state.category.detail = null;
      state.category.query = '';
      state.category.loadingDetail = false;
      renderContent();
      if (state.category.selectedId != null) await loadCategoryDetail(state.category.selectedId, {});
      return;
    }
    renderContent();
    if (prev != null) await loadCategoryDetail(prev, { silent: true });
  }

  function updateCategoryEntriesDOM() {
    const el = $('catEntries');
    if (!el || state.view !== 'category') return;
    el.innerHTML = renderCategoryItemsHTML();
    const countEl = $('catResultCount');
    if (countEl) countEl.textContent = catEntriesCountText();
    const wrap = el.parentNode ? el.parentNode.querySelector('.cat-search-wrap') : null;
    if (wrap) {
      const input = wrap.querySelector('#catSearchInput');
      const clear = wrap.querySelector('.cat-search-clear');
      if (input && (state.category.query || '')) {
        if (!clear) {
          const b = document.createElement('button');
          b.className = 'cat-search-clear';
          b.dataset.action = 'cat-clear-query';
          b.title = '清除检索';
          b.setAttribute('aria-label', '清除检索');
          b.textContent = '×';
          wrap.appendChild(b);
        }
      } else if (clear) {
        clear.remove();
      }
    }
  }

  function scheduleCategoryRefresh() {
    clearTimeout(categoryRefreshTimer);
    categoryRefreshTimer = setTimeout(function () {
      categoryRefreshTimer = null;
      if (state.view !== 'category' || state.category.selectedId == null) return;
      if (document.activeElement && document.activeElement.id === 'catSearchInput') return;
      loadCategoryDetail(state.category.selectedId, { silent: true });
    }, 350);
  }

  async function addCategoryItemViaDialog(kind) {
    const cat = selectedCategory();
    if (!cat) return;
    try {
      const p = await api(kind === 'dir' ? 'ChooseCategoryDirectory' : 'ChooseCategoryFile');
      if (!p) return;
      await api('AddCategoryItem', cat.id, p);
      toast((kind === 'dir' ? '已添加目录：' : '已添加文件：') + p, 'success', 3400);
      await reloadSelectedCategory();
    } catch (e) {
      toast(normalizeErr(e), 'error', 4600);
    }
  }

  async function removeCategoryItem(itemId) {
    const cat = selectedCategory();
    if (!cat) return;
    const detail = state.category.detail;
    const item = detail && detail.items ? detail.items.filter(function (it) { return it.id === itemId; })[0] : null;
    if (!item) return;
    try {
      await api('RemoveCategoryItem', cat.id, itemId);
      toast('已从分类移出「' + item.name + '」（磁盘文件未删除）', 'success', 3000);
      await reloadSelectedCategory();
    } catch (e) {
      toast(normalizeErr(e), 'error', 4200);
    }
  }

  function openCategoryNameModal(mode, catId) {
    const cat = mode === 'rename' ? (catId != null ? findCategoryById(catId) : selectedCategory()) : null;
    if (mode === 'rename' && !cat) return;
    const modal = $('modal');
    const title = mode === 'new' ? '新建分类' : '重命名分类';
    modal.innerHTML = '<div class="modal-icon teal">' + icon('tag') + '</div>' +
      '<h3 class="modal-title">' + title + '</h3>' +
      '<p class="modal-text">' + (mode === 'new' ? '创建一个新的分类，随后可向其中添加指定文件或目录。' : '修改分类名称，不影响分类内的条目与磁盘文件。') + '</p>' +
      '<input class="modal-input" id="catNameInput" type="text" maxlength="40" autocomplete="off" spellcheck="false" placeholder="输入分类名称（最多 40 个字符）" value="' + esc(cat ? cat.name : '') + '">' +
      '<div class="modal-error" id="catNameError" hidden></div>' +
      '<div class="modal-actions"><button class="btn-ghost" id="modalCancel">取消</button><button class="btn-primary" id="modalConfirm">' + (mode === 'new' ? '创建分类' : '保存名称') + '</button></div>';
    const mask = $('modalMask');
    mask.hidden = false;
    mask.onclick = function (ev) { if (ev.target === mask) closeModal(); };
    $('modalCancel').onclick = closeModal;
    const input = $('catNameInput');
    const errEl = $('catNameError');
    const btn = $('modalConfirm');
    let busy = false;
    const submit = async function () {
      if (busy) return;
      const name = (input.value || '').trim();
      if (!name) {
        errEl.hidden = false;
        errEl.textContent = '请输入分类名称';
        input.focus();
        return;
      }
      errEl.hidden = true;
      busy = true;
      btn.disabled = true;
      btn.textContent = mode === 'new' ? '正在创建…' : '正在保存…';
      try {
        if (mode === 'new') {
          const created = await api('CreateCategory', name);
          await refreshCategoryList();
          closeModal();
          state.category.selectedId = created.id;
          state.category.detail = null;
          state.category.query = '';
          toast('已创建分类「' + created.name + '」', 'success', 2400);
          renderContent();
          await loadCategoryDetail(created.id, { silent: true });
        } else {
          await api('RenameCategory', cat.id, name);
          closeModal();
          toast('已重命名为「' + name + '」', 'success', 2400);
          await reloadSelectedCategory();
        }
      } catch (e) {
        busy = false;
        btn.disabled = false;
        btn.textContent = mode === 'new' ? '创建分类' : '保存名称';
        errEl.hidden = false;
        errEl.textContent = normalizeErr(e);
        input.focus();
      }
    };
    btn.onclick = submit;
    input.onkeydown = function (ev) {
      if (ev.key === 'Enter') { ev.preventDefault(); submit(); }
    };
    setTimeout(function () { input.focus(); input.select(); }, 30);
  }

  function openDeleteCategoryModal(catId) {
    const cat = catId != null ? findCategoryById(catId) : selectedCategory();
    if (!cat) return;
    const modal = $('modal');
    modal.innerHTML = '<div class="modal-icon">' + icon('trash') + '</div>' +
      '<h3 class="modal-title">删除分类「' + esc(cat.name) + '」？</h3>' +
      '<p class="modal-text">只会删除该分类及其条目关联，<strong>不会删除磁盘上的任何文件或目录</strong>。</p>' +
      '<div class="modal-actions"><button class="btn-ghost" id="modalCancel">取消</button><button class="btn-danger" id="modalConfirm">删除分类</button></div>';
    const mask = $('modalMask');
    mask.hidden = false;
    mask.onclick = function (ev) { if (ev.target === mask) closeModal(); };
    $('modalCancel').onclick = closeModal;
    $('modalConfirm').onclick = async function () {
      const btn = $('modalConfirm');
      btn.disabled = true;
      btn.textContent = '正在删除…';
      try {
        await api('DeleteCategory', cat.id);
        closeModal();
        toast('已删除分类「' + cat.name + '」', 'success', 2600);
        await reloadSelectedCategory();
      } catch (e) {
        closeModal();
        toast(normalizeErr(e), 'error', 4200);
      }
    };
  }

  function openClearCategoryModal() {
    const cat = selectedCategory();
    const detail = state.category.detail;
    if (!cat || !detail) return;
    const items = detail.items || [];
    if (!items.length) {
      toast('分类中还没有可清理的条目', 'error');
      return;
    }
    const pathsHtml = items.slice(0, 30).map(function (it) {
      return '<div class="clear-target-row"><span class="clear-target-kind">' + (it.itemType === 'dir' ? '目录' : '文件') + '</span><span class="clear-target-path">' + esc(it.path) + '</span></div>';
    }).join('') + (items.length > 30 ? '<div class="clear-target-more">… 以及其余 ' + (items.length - 30) + ' 个条目</div>' : '');
    const modal = $('modal');
    modal.innerHTML = '<div class="modal-head-row">' +
        '<div class="modal-icon">' + icon('alert') + '</div>' +
        '<h3 class="modal-title">全部清理以下目录下的所有文件及子目录？</h3>' +
      '</div>' +
      '<p class="modal-text">执行此操作后永久删除，不进回收站，无法恢复，谨慎操作！</p>' +
      '<div class="clear-target-list">' + pathsHtml + '</div>' +
      '<label class="modal-check"><input type="checkbox" id="catClearAck"><span>我确认清理以上目录内的全部内容，且无法恢复</span></label>' +
      '<div class="modal-actions"><button class="btn-ghost" id="modalCancel">取消</button><button class="btn-danger" id="modalConfirm" disabled>确认全部清理</button></div>';
    const mask = $('modalMask');
    mask.hidden = false;
    mask.onclick = function (ev) { if (ev.target === mask) closeModal(); };
    $('modalCancel').onclick = closeModal;
    const ack = $('catClearAck');
    const btn = $('modalConfirm');
    ack.onchange = function () { btn.disabled = !ack.checked; };
    btn.onclick = async function () {
      if (btn.disabled) return;
      btn.disabled = true;
      ack.disabled = true;
      btn.textContent = '正在清理…';
      try {
        const res = await api('ClearCategory', cat.id);
        closeModal();
        await reloadSelectedCategory();
        refreshRootsDebounced(200);
        const removed = (res.removedFiles || 0) + (res.removedDirs || 0);
        const summary = '已清理 ' + fmtCount(res.removedFiles || 0) + ' 个文件、' + fmtCount(res.removedDirs || 0) + ' 个子目录，释放 ' + fmtSize(res.removedBytes || 0);
        if (res.failures && res.failures.length) {
          toast(summary + '；但有 ' + res.failures.length + ' 项失败：' + res.failures[0].path + '（' + res.failures[0].error + '）', 'error', 7000);
        } else if (!removed) {
          toast('目录内没有可清理的文件或子目录', 'success', 3000);
        } else {
          toast(summary, 'success', 4200);
        }
      } catch (e) {
        closeModal();
        toast(normalizeErr(e), 'error', 5200);
      }
    };
  }

  // ---------------- 加入分类：右键菜单与分类选择弹窗 ----------------

  function hideContextMenu() {
    const m = $('contextMenu');
    if (!m) return;
    m.hidden = true;
    m.innerHTML = '';
    contextMenuTarget = null;
  }

  function showContextMenu(x, y, target) {
    const m = $('contextMenu');
    if (!m || !target) return;
    contextMenuTarget = target;
    const isDir = target.kind === 'dir';
    m.innerHTML = '<div class="context-menu-head">' +
        '<span class="context-menu-ico">' + icon(isDir ? 'folder' : 'file') + '</span>' +
        '<span class="context-menu-name">' + esc(target.name) + '</span>' +
      '</div>' +
      '<div class="context-menu-sep"></div>' +
      '<button type="button" class="context-menu-item" data-action="ctx-add-category">' + icon('tagPlus') + '<span>加入分类…</span></button>';
    m.style.left = '0px';
    m.style.top = '0px';
    m.hidden = false;
    const rect = m.getBoundingClientRect();
    const pad = 8;
    let left = x;
    let top = y;
    if (left + rect.width > window.innerWidth - pad) left = Math.max(pad, x - rect.width);
    if (top + rect.height > window.innerHeight - pad) top = Math.max(pad, y - rect.height);
    m.style.left = left + 'px';
    m.style.top = top + 'px';
  }

  function onContentContextMenu(e) {
    const treeRow = e.target.closest('.tree-row');
    const fileRow = e.target.closest('.file-row');
    const resultRow = e.target.closest('.result-row');
    let target = null;
    if (treeRow) {
      const p = treeRow.dataset.dirPath;
      if (p) {
        const nameEl = treeRow.querySelector('.tree-name');
        target = { path: p, kind: 'dir', name: nameEl ? nameEl.textContent : p };
      }
    } else if (fileRow) {
      const p = fileRow.dataset.filePath;
      if (p) {
        const nameEl = fileRow.querySelector('.file-name');
        target = { path: p, kind: 'file', name: nameEl ? nameEl.textContent : p };
      }
    } else if (resultRow) {
      const p = resultRow.dataset.path;
      if (p) {
        const nameEl = resultRow.querySelector('.result-name');
        target = { path: p, kind: resultRow.dataset.kind === 'dir' ? 'dir' : 'file', name: nameEl ? nameEl.textContent : p };
      }
    }
    if (!target) {
      hideContextMenu();
      return;
    }
    e.preventDefault();
    showContextMenu(e.clientX, e.clientY, target);
  }

  function onContextMenuClick(e) {
    e.stopPropagation();
    const item = e.target.closest('[data-action="ctx-add-category"]');
    if (!item) return;
    const target = contextMenuTarget;
    hideContextMenu();
    if (target) openCategoryPicker(target.path, target.kind, target.name);
  }

  function closeCategoryPicker() {
    categoryPickerTarget = null;
    closeModal();
  }

  function renderCategoryPickerListHTML(cats) {
    if (!cats || !cats.length) {
      return '<div class="cat-pick-empty">还没有分类，可在下方输入名称新建并加入</div>';
    }
    return cats.map(function (c) {
      return '<button type="button" class="cat-pick-row" data-pick-cat="' + c.id + '" data-pick-name="' + esc(c.name) + '">' +
        '<span class="cat-pick-ico">' + icon('tag') + '</span>' +
        '<span class="cat-pick-main"><span class="cat-pick-name">' + esc(c.name) + '</span><span class="cat-pick-sub">' + fmtCount(c.itemCount || 0) + ' 个条目</span></span>' +
        '<span class="cat-pick-plus">' + icon('plus') + '</span>' +
      '</button>';
    }).join('');
  }

  function showCategoryPickerError(msg) {
    const el = $('catPickError');
    if (!el) return;
    if (msg) {
      el.hidden = false;
      el.textContent = msg;
    } else {
      el.hidden = true;
      el.textContent = '';
    }
  }

  async function addPickedPathToCategory(catId, catName) {
    const t = categoryPickerTarget;
    if (!t) return false;
    showCategoryPickerError('');
    const listEl = $('catPickList');
    if (listEl) {
      Array.prototype.forEach.call(listEl.querySelectorAll('button'), function (b) { b.disabled = true; });
      listEl.classList.add('busy');
    }
    const targetName = t.name;
    try {
      await api('AddCategoryItem', catId, t.path);
      closeCategoryPicker();
      toast('已加入分类「' + catName + '」：' + targetName, 'success', 3000);
      try { await refreshCategoryList(); } catch (err) { /* ignore */ }
      if (state.view === 'category') {
        renderContent();
        if (state.category.selectedId != null) await loadCategoryDetail(state.category.selectedId, { silent: true });
      }
      return true;
    } catch (e) {
      if (listEl) {
        listEl.classList.remove('busy');
        Array.prototype.forEach.call(listEl.querySelectorAll('button'), function (b) { b.disabled = false; });
      }
      showCategoryPickerError(normalizeErr(e));
      return false;
    }
  }

  async function openCategoryPicker(path, kind, name) {
    if (!path) return;
    hideContextMenu();
    categoryPickerTarget = { path: path, kind: kind === 'dir' ? 'dir' : 'file', name: name || path };
    const modal = $('modal');
    modal.innerHTML = '<div class="modal-icon teal">' + icon('tagPlus') + '</div>' +
      '<h3 class="modal-title">加入分类</h3>' +
      '<p class="modal-text">选择要将以下' + (categoryPickerTarget.kind === 'dir' ? '目录' : '文件') + '加入的分类：</p>' +
      '<div class="modal-path">' + esc(categoryPickerTarget.path) + '</div>' +
      '<div class="cat-pick-list" id="catPickList"><div class="cat-pick-loading"><span class="spinner"></span>正在加载分类…</div></div>' +
      '<div class="cat-pick-new"><input class="modal-input" id="catPickNewInput" type="text" maxlength="40" autocomplete="off" spellcheck="false" placeholder="输入新分类名称并加入"><button class="btn-primary" id="catPickNewBtn">新建并加入</button></div>' +
      '<div class="modal-error" id="catPickError" hidden></div>' +
      '<div class="modal-actions"><button class="btn-ghost" id="modalCancel">取消</button></div>';
    const mask = $('modalMask');
    mask.hidden = false;
    mask.onclick = function (ev) { if (ev.target === mask) closeCategoryPicker(); };
    $('modalCancel').onclick = closeCategoryPicker;
    const listEl = $('catPickList');
    modal.onclick = function (ev) {
      const row = ev.target.closest('[data-pick-cat]');
      if (!row || row.disabled) return;
      addPickedPathToCategory(Number(row.dataset.pickCat), row.dataset.pickName || '');
    };
    const newInput = $('catPickNewInput');
    const newBtn = $('catPickNewBtn');
    const submitNew = async function () {
      if (newBtn.disabled) return;
      const newName = (newInput.value || '').trim();
      if (!newName) {
        showCategoryPickerError('请输入分类名称');
        newInput.focus();
        return;
      }
      showCategoryPickerError('');
      newBtn.disabled = true;
      const oldText = newBtn.textContent;
      newBtn.textContent = '正在创建…';
      try {
        const created = await api('CreateCategory', newName);
        let list = [];
        try { list = await refreshCategoryList(); } catch (err) { /* ignore */ }
        if (listEl) listEl.innerHTML = renderCategoryPickerListHTML(list);
        newInput.value = '';
        if (created && created.id != null) {
          const ok = await addPickedPathToCategory(created.id, created.name || newName);
          if (ok) return;
        }
      } catch (e) {
        showCategoryPickerError(normalizeErr(e));
      } finally {
        if (document.body.contains(newBtn)) {
          newBtn.disabled = false;
          newBtn.textContent = oldText;
        }
      }
    };
    newBtn.onclick = submitNew;
    newInput.onkeydown = function (ev) {
      if (ev.key === 'Enter') { ev.preventDefault(); submitNew(); }
    };
    try {
      const list = await api('ListCategories');
      if (!categoryPickerTarget || categoryPickerTarget.path !== path) return;
      state.category.list = Array.isArray(list) ? list : [];
      if (listEl) listEl.innerHTML = renderCategoryPickerListHTML(state.category.list);
    } catch (e) {
      if (!categoryPickerTarget) return;
      if (listEl) listEl.innerHTML = '<div class="cat-pick-empty error">' + esc(normalizeErr(e)) + '</div>';
    }
    setTimeout(function () {
      const inp = $('catPickNewInput');
      if (inp && !$('modalMask').hidden) inp.focus();
    }, 30);
  }

  // ---------------- 渲染：动态抽屉 ----------------

  function renderDrawer() {
    const body = $('drawerBody');
    if (!body) return;
    const list = state.activities || [];
    const sub = $('drawerSub');
    if (!list.length) {
      sub.textContent = '监听目录发生变化后，会在这里即时出现';
      body.innerHTML = '<div class="drawer-empty">' + icon('activity') + '<div>暂无变更动态</div><div>当监听目录内新增、修改或删除文件或文件夹时，<br>会在这里实时出现并同步更新统计</div></div>';
      return;
    }
    sub.textContent = '最近 ' + list.length + ' 条 · 自动捕获目录变更并逐层同步统计';
    body.innerHTML = list.map(renderActivityItem).join('');
  }

  function renderActivityItem(a) {
    const map = {
      created: ['+', '新增'],
      modified: ['~', '修改'],
      deleted: ['−', '删除'],
      batch: ['≡', '批量']
    };
    const pair = map[a.kind] || ['·', '变更'];
    const typeLabel = a.itemType === 'dir' ? '文件夹' : '文件';
    const verbLabel = a.kind === 'batch' ? '多项变更' : (pair[1] + typeLabel);
    const delta = Number(a.sizeDelta) || 0;
    const deltaCls = delta > 0 ? 'up' : delta < 0 ? 'down' : 'zero';
    const deltaText = delta === 0 ? '' : (delta > 0 ? '+' : '−') + fmtSize(Math.abs(delta));
    const timeText = fmtActivityTime(a.time);
    return '<div class="act-item" data-act-id="' + a.id + '" title="点击进入所在目录">' +
      '<div class="act-ico ' + esc(a.kind) + '">' + pair[0] + '</div>' +
      '<div class="act-main">' +
        '<div class="act-name">' + esc(a.name) + '</div>' +
        '<div class="act-path">' + esc(parentOf(a.path)) + '</div>' +
        '<div class="act-meta"><span>' + esc(verbLabel) + '</span>' + (a.rootName ? '<span>· ' + esc(a.rootName) + '</span>' : '') + '<span>· ' + esc(timeText) + '</span>' + (deltaText ? '<span class="act-delta ' + deltaCls + '">' + esc(deltaText) + '</span>' : '') + '</div>' +
      '</div>' +
    '</div>';
  }

  async function refreshActivities() {
    try {
      const acts = await api('GetActivities', 150);
      state.activities = acts || [];
      renderDrawer();
    } catch (e) { /* ignore */ }
  }

  function openDrawer() {
    state.drawerOpen = true;
    state.unread = 0;
    updateBadge();
    const drawer = $('drawer');
    drawer.classList.add('open');
    drawer.setAttribute('aria-hidden', 'false');
    $('drawerMask').hidden = false;
    renderDrawer();
    refreshActivities();
  }

  function closeDrawer() {
    state.drawerOpen = false;
    const drawer = $('drawer');
    drawer.classList.remove('open');
    drawer.setAttribute('aria-hidden', 'true');
    $('drawerMask').hidden = true;
  }

  // ---------------- 数据加载与导航 ----------------

  async function loadDirectory(rootId, path, opts) {
    opts = opts || {};
    const seq = ++dirReqSeq;
    dirIncrementalSeq += 1;
    const isSilent = !!opts.silent;
    if (!isSilent) {
      state.view = 'dir';
      state.currentRootId = rootId;
      state.currentPath = path || '';
      state.loadingDir = true;
      locateSeq += 1;
      resetFileSelection();
      renderRoots();
      renderContent();
    }
    try {
      const listing = await api('GetDirectory', rootId, path || '');
      if (seq !== dirReqSeq) return;
      state.loadingDir = false;
      state.listing = listing;
      state.currentRootId = rootId;
      state.currentPath = (listing.dir && listing.dir.path) || path || '';
      if (listing.root && listing.root.id != null) updateRootFromView(listing.root);
      const newTreeKey = treeKeyOf(rootId, state.currentPath);
      const sameTree = state.tree.key === newTreeKey;
      if (!sameTree) {
        state.tree.key = newTreeKey;
        state.tree.expanded = {};
        state.tree.children = {};
        syncRootTreeChildren();
        const rootPath = treeRootPath();
        if (rootPath) state.tree.expanded[rootPath] = true;
        if (state.fileView.path) resetFileSelection();
      } else if (state.listing && state.listing.exists) {
        syncRootTreeChildren();
        pruneTreeState();
      }
      renderRoots();
      renderSideFoot();
      renderWatchPill();
      renderScanBanner();
      if (state.view === 'search') return;
      state.view = 'dir';
      renderContent({ preserveScroll: isSilent });
      if (sameTree) {
        refreshExpandedTreeNodes();
        if (state.fileView.path) {
          loadSelectedDirFiles(state.fileView.path, state.fileView.name, { silent: true });
        }
      }
    } catch (e) {
      if (seq !== dirReqSeq) return;
      state.loadingDir = false;
      const msg = normalizeErr(e);
      if (/已不存在|不在已添加/.test(msg)) {
        const root = findRoot(rootId);
        if (root && (isSilent || (state.currentPath && state.currentPath.toLowerCase() !== root.path.toLowerCase()))) {
          toast(msg, 'error', 3600);
          state.listing = null;
          await loadDirectory(rootId, root.path, { silent: false });
          return;
        }
      }
      if (!isSilent) {
        toast(msg, 'error');
        state.view = state.currentRootId ? 'dir' : 'empty';
        renderContent();
      }
    }
  }

  function scheduleDirRefresh(immediate) {
    clearTimeout(dirRefreshTimer);
    dirRefreshTimer = setTimeout(function () {
      dirRefreshTimer = null;
      if (state.view === 'dir' && state.currentRootId != null && state.currentPath) {
        loadDirectory(state.currentRootId, state.currentPath, { silent: true });
      }
    }, immediate ? 40 : 180);
  }

  // 文件监听触发的刷新：只取回数据并局部更新 DOM，不重建页面、不显示 loading。
  function scheduleDirIncrementalRefresh(immediate) {
    clearTimeout(dirRefreshTimer);
    dirRefreshTimer = setTimeout(function () {
      dirRefreshTimer = null;
      if (state.view !== 'dir' || state.currentRootId == null) return;
      if (!state.listing || !state.listing.exists) {
        loadDirectory(state.currentRootId, state.currentPath, { silent: true });
        return;
      }
      const seqBefore = dirIncrementalSeq;
      refreshDirIncremental().then(function (ok) {
        if (ok) return;
        // 已有更新的增量刷新或目录切换发起时，不再触发整页兜底刷新。
        if (dirIncrementalSeq !== seqBefore + 1) return;
        if (state.view === 'dir' && state.currentRootId != null) {
          loadDirectory(state.currentRootId, state.currentPath, { silent: true });
        }
      });
    }, immediate ? 80 : 180);
  }

  async function selectRoot(id, opts) {
    opts = opts || {};
    const r = findRoot(id);
    if (!r) return;
    if (opts.clearSearch !== false) clearSearchInput(true);
    state.view = 'dir';
    state.currentRootId = id;
    state.currentPath = opts.rootPath || r.path;
    state.listing = null;
    renderRoots();
    await loadDirectory(id, state.currentPath, { silent: false });
  }

  // ---------------- 搜索逻辑 ----------------

  function renderSearchChrome() {
    const has = !!state.search.input;
    const clear = $('searchClear');
    const kbd = $('searchKbd');
    const box = $('searchBox');
    if (clear) clear.hidden = !has;
    if (kbd) kbd.style.display = has ? 'none' : '';
    if (box) box.classList.toggle('has-value', has);
  }

  async function doSearch(silent) {
    const q = state.search.input.trim();
    if (!q) {
      clearSearchInput(false);
      return;
    }
    const seq = ++state.search.seq;
    state.view = 'search';
    state.search.query = q;
    if (!silent) {
      state.search.loading = true;
      state.search.result = null;
    }
    if (!silent || state.view !== 'search') renderContent();
    const root = currentRoot();
    let rootId = 0;
    let scopePath = '';
    if (root && state.search.scope === 'root') {
      rootId = root.id;
    } else if (root && state.search.scope === 'dir') {
      rootId = root.id;
      scopePath = state.currentPath || root.path;
    }
    try {
      const res = await api('Search', {
        query: q,
        rootId: rootId,
        scopePath: scopePath,
        kind: state.search.kind,
        sort: state.search.sort,
        limit: 200,
        offset: 0
      });
      if (seq !== state.search.seq) return;
      state.search.loading = false;
      state.search.result = res;
      if (state.view === 'search') {
        if (silent && patchSearchResultsDOM()) return;
        renderSearchView({ preserveScroll: !!silent });
      }
    } catch (e) {
      if (seq !== state.search.seq) return;
      state.search.loading = false;
      if (!silent) toast(normalizeErr(e), 'error');
      if (state.view === 'search') renderSearchView({ preserveScroll: !!silent });
    }
  }

  function scheduleSearchRefresh() {
    clearTimeout(searchRefreshTimer);
    searchRefreshTimer = setTimeout(function () {
      searchRefreshTimer = null;
      if (state.view === 'search' && state.search.input.trim()) doSearch(true);
    }, 240);
  }

  function clearSearchInput(silent) {
    clearTimeout(searchTimer);
    clearTimeout(searchRefreshTimer);
    state.search.seq += 1;
    state.search.input = '';
    state.search.query = '';
    state.search.result = null;
    state.search.loading = false;
    const inp = $('searchInput');
    if (inp) inp.value = '';
    renderSearchChrome();
    if (silent) return;
    if (state.view === 'search') {
      state.view = state.currentRootId != null ? 'dir' : (state.roots.length ? 'dir' : 'empty');
      if (state.view === 'dir' && state.currentRootId != null) {
        if (state.listing && state.listing.dir && state.listing.dir.path === state.currentPath) renderContent();
        else loadDirectory(state.currentRootId, state.currentPath, { silent: false });
      } else {
        renderContent();
      }
    }
  }

  function onSearchInput(e) {
    state.search.input = e.target.value;
    renderSearchChrome();
    clearTimeout(searchTimer);
    if (!state.search.input.trim()) {
      clearSearchInput(false);
      return;
    }
    searchTimer = setTimeout(function () { doSearch(false); }, 170);
  }

  // ---------------- 操作 ----------------

  async function onAddRoot() {
    if (state.adding) return;
    state.adding = true;
    const btns = [$('btnAddRoot'), $('btnSideAdd')];
    btns.forEach(function (b) { if (b) b.disabled = true; });
    try {
      const dir = await api('ChooseDirectory');
      if (!dir) return;
      const rv = await api('AddRoot', dir);
      await refreshRoots();
      await selectRoot(rv.id, { rootPath: rv.path, clearSearch: true });
      toast('已添加「' + rv.name + '」，正在建立索引', 'success', 2800);
    } catch (e) {
      toast(normalizeErr(e), 'error', 4400);
    } finally {
      state.adding = false;
      btns.forEach(function (b) { if (b) b.disabled = false; });
    }
  }

  async function onRescan(id) {
    const r = findRoot(id);
    if (!r) return;
    try {
      await api('RescanRoot', id);
      toast('已开始重新扫描「' + r.name + '」', 'success', 2200);
    } catch (e) {
      const msg = normalizeErr(e);
      toast(msg, /扫描中/.test(msg) ? 'success' : 'error', 2600);
    }
  }

  function onRootListClick(e) {
    const item = e.target.closest('.root-item');
    if (!item) return;
    const id = Number(item.dataset.rootId);
    const actBtn = e.target.closest('.root-act');
    if (actBtn) {
      e.stopPropagation();
      if (actBtn.dataset.act === 'rescan') onRescan(id);
      else if (actBtn.dataset.act === 'remove') openRemoveModal(id);
      return;
    }
    selectRoot(id, { clearSearch: true });
  }

  function openRemoveModal(id) {
    const r = findRoot(id);
    if (!r) return;
    const modal = $('modal');
    modal.innerHTML = '<div class="modal-icon">' + icon('trash') + '</div>' +
      '<h3 class="modal-title">移除「' + esc(r.name) + '」？</h3>' +
      '<p class="modal-text">只会删除本工具里的索引缓存并停止监听，<strong>不会删除硬盘上的任何文件</strong>。</p>' +
      '<div class="modal-path">' + esc(r.path) + '</div>' +
      '<div class="modal-actions"><button class="btn-ghost" id="modalCancel">取消</button><button class="btn-danger" id="modalConfirm">移除目录</button></div>';
    const mask = $('modalMask');
    mask.hidden = false;
    mask.onclick = function (ev) { if (ev.target === mask) closeModal(); };
    $('modalCancel').onclick = closeModal;
    $('modalConfirm').onclick = async function () {
      const btn = $('modalConfirm');
      btn.disabled = true;
      btn.textContent = '正在移除…';
      try {
        await api('RemoveRoot', id);
        closeModal();
        const wasCurrent = state.currentRootId === id;
        await refreshRoots();
        if (wasCurrent) {
          clearSearchInput(true);
          state.currentRootId = null;
          state.currentPath = '';
          state.listing = null;
          state.view = 'empty';
          renderRoots();
          renderContent();
          if (state.roots.length) await selectRoot(state.roots[0].id, { clearSearch: true });
        }
        toast('已移除「' + r.name + '」', 'success', 2600);
      } catch (e) {
        closeModal();
        toast(normalizeErr(e), 'error', 4200);
      }
    };
  }

  async function locateInExplorer(path, selectItem) {
    try {
      await api('OpenInExplorer', path, selectItem !== false);
    } catch (e) {
      toast(normalizeErr(e), 'error');
    }
  }

  async function openPath(path) {
    try {
      await api('OpenPath', path);
    } catch (e) {
      toast(normalizeErr(e), 'error');
    }
  }

  function fallbackCopy(text) {
    const ta = document.createElement('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.left = '-9999px';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.focus();
    ta.select();
    let ok = false;
    try { ok = document.execCommand('copy'); } catch (e) { ok = false; }
    document.body.removeChild(ta);
    if (!ok) throw new Error('copy failed');
  }

  async function copyText(text) {
    try {
      if (navigator.clipboard && typeof navigator.clipboard.writeText === 'function') {
        await navigator.clipboard.writeText(text);
      } else {
        fallbackCopy(text);
      }
      toast('路径已复制到剪贴板', 'success', 1800);
    } catch (e) {
      try {
        fallbackCopy(text);
        toast('路径已复制到剪贴板', 'success', 1800);
      } catch (err) {
        toast('复制失败，请手动复制', 'error', 2600);
      }
    }
  }

  // ---------------- 内容区事件 ----------------

  function onContentClick(e) {
    const toggleBtn = e.target.closest('[data-action="tree-toggle"]');
    if (toggleBtn) {
      e.stopPropagation();
      const treePath = toggleBtn.dataset.treePath;
      if (treePath) toggleTreePath(treePath);
      return;
    }
    const locateBtn = e.target.closest('[data-action="locate-dir"], [data-action="locate-file"], [data-action="locate-result"]');
    if (locateBtn) {
      e.stopPropagation();
      const row = locateBtn.closest('.tree-row, .dir-row, .file-row, .result-row');
      if (row) {
        const p = row.dataset.dirPath || row.dataset.filePath || row.dataset.path;
        if (p) locateInExplorer(p, true);
      }
      return;
    }
    const openFileBtn = e.target.closest('[data-action="open-file"]');
    if (openFileBtn) {
      e.stopPropagation();
      const row = openFileBtn.closest('.file-row');
      if (row && row.dataset.filePath) openPath(row.dataset.filePath);
      return;
    }
    const addCatBtn = e.target.closest('[data-action="add-cat-current"], [data-action="add-cat-row"], [data-action="add-cat-file"], [data-action="add-cat-result"]');
    if (addCatBtn) {
      e.stopPropagation();
      const act = addCatBtn.dataset.action;
      let p = '';
      let kind = 'dir';
      let name = '';
      if (act === 'add-cat-current') {
        p = state.currentPath || (state.listing && state.listing.dir && state.listing.dir.path) || '';
        kind = 'dir';
        name = (state.listing && state.listing.dir && state.listing.dir.name) || p;
      } else if (act === 'add-cat-row') {
        const row = addCatBtn.closest('.tree-row');
        if (row) {
          p = row.dataset.dirPath || '';
          const n = row.querySelector('.tree-name');
          name = n ? n.textContent : p;
        }
      } else if (act === 'add-cat-file') {
        const row = addCatBtn.closest('.file-row');
        if (row) {
          p = row.dataset.filePath || '';
          kind = 'file';
          const n = row.querySelector('.file-name');
          name = n ? n.textContent : p;
        }
      } else if (act === 'add-cat-result') {
        const row = addCatBtn.closest('.result-row');
        if (row) {
          p = row.dataset.path || '';
          kind = row.dataset.kind === 'dir' ? 'dir' : 'file';
          const n = row.querySelector('.result-name');
          name = n ? n.textContent : p;
        }
      }
      if (p) openCategoryPicker(p, kind, name);
      return;
    }
    const catActionBtn = e.target.closest('[data-action="cat-refresh"], [data-action="cat-rename"], [data-action="cat-delete"]');
    if (catActionBtn) {
      e.stopPropagation();
      const catId = Number(catActionBtn.dataset.catId);
      const catAct = catActionBtn.dataset.action;
      if (catAct === 'cat-refresh') refreshCategoryById(catId);
      else if (catAct === 'cat-rename') openCategoryNameModal('rename', catId);
      else if (catAct === 'cat-delete') openDeleteCategoryModal(catId);
      return;
    }
    const catRow = e.target.closest('.cat-row');
    if (catRow) {
      selectCategory(Number(catRow.dataset.catId));
      return;
    }
    const crumb = e.target.closest('.crumb');
    if (crumb) {
      const p = crumb.dataset.crumb;
      if (p && state.currentRootId != null) onCrumbClick(p, crumb.dataset.crumbName || crumb.textContent || '');
      return;
    }
    const treeRow = e.target.closest('.tree-row');
    if (treeRow && state.currentRootId != null) {
      const nameEl = treeRow.querySelector('.tree-name');
      selectTreeDirectory(treeRow.dataset.dirPath, nameEl ? nameEl.textContent : '');
      return;
    }
    const dirRow = e.target.closest('.dir-row');
    if (dirRow && state.currentRootId != null) {
      loadDirectory(state.currentRootId, dirRow.dataset.dirPath, { silent: false });
      return;
    }
    const resultRow = e.target.closest('.result-row');
    if (resultRow) {
      const kind = resultRow.dataset.kind;
      const rootId = Number(resultRow.dataset.rootId);
      const p = resultRow.dataset.path;
      if (kind === 'dir') {
        clearSearchInput(true);
        loadDirectory(rootId, p, { silent: false });
      } else {
        openPath(p);
      }
      return;
    }
    const actionEl = e.target.closest('[data-action]');
    if (!actionEl) return;
    const action = actionEl.dataset.action;
    if (action === 'clear-tree-selection') {
      clearTreeSelection();
    } else if (action === 'up') {
      if (state.listing && state.listing.parentPath) loadDirectory(state.currentRootId, state.listing.parentPath, { silent: false });
    } else if (action === 'rescan') {
      if (state.currentRootId != null) onRescan(state.currentRootId);
    } else if (action === 'open-folder') {
      if (state.currentPath) locateInExplorer(state.currentPath, false);
    } else if (action === 'copy-path') {
      if (state.currentPath) copyText(state.currentPath);
    } else if (action === 'cat-new') {
      openCategoryNameModal('new');
    } else if (action === 'cat-add-dir') {
      addCategoryItemViaDialog('dir');
    } else if (action === 'cat-add-file') {
      addCategoryItemViaDialog('file');
    } else if (action === 'cat-clear') {
      openClearCategoryModal();
    } else if (action === 'cat-remove-item') {
      e.stopPropagation();
      removeCategoryItem(Number(actionEl.dataset.itemId));
    } else if (action === 'cat-locate-entry') {
      e.stopPropagation();
      if (actionEl.dataset.path) locateInExplorer(actionEl.dataset.path, true);
    } else if (action === 'cat-entry-open') {
      const p = actionEl.dataset.path;
      if (!p) return;
      if (actionEl.dataset.kind === 'dir') locateInExplorer(p, false);
      else openPath(p);
    } else if (action === 'cat-clear-query') {
      state.category.query = '';
      const inp = $('catSearchInput');
      if (inp) { inp.value = ''; inp.focus(); }
      updateCategoryEntriesDOM();
    }
  }

  function onContentInput(e) {
    if (e.target && e.target.id === 'catSearchInput') {
      state.category.query = e.target.value || '';
      updateCategoryEntriesDOM();
    }
  }

  function onContentChange(e) {
    const id = e.target.id;
    if (id === 'fileSort') {
      state.sortingFiles = e.target.value;
      updateFilePanelDOM(false);
    } else if (id === 'searchScope') {
      state.search.scope = e.target.value;
      doSearch(false);
    } else if (id === 'searchKind') {
      state.search.kind = e.target.value;
      doSearch(false);
    } else if (id === 'searchSort') {
      state.search.sort = e.target.value;
      doSearch(false);
    }
  }

  function onDrawerItemClick(e) {
    const item = e.target.closest('.act-item');
    if (!item) return;
    const id = Number(item.dataset.actId);
    let a = null;
    for (let i = 0; i < state.activities.length; i += 1) {
      if (state.activities[i].id === id) { a = state.activities[i]; break; }
    }
    if (!a) return;
    const root = findRoot(a.rootId);
    if (!root) return;
    closeDrawer();
    clearSearchInput(true);
    loadDirectory(root.id, parentOf(a.path), { silent: false });
  }

  // ---------------- 键盘 ----------------

  function isTypingTarget(t) {
    if (!t) return false;
    const tag = t.tagName;
    return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || t.isContentEditable;
  }

  function onGlobalKeydown(e) {
    if ((e.ctrlKey || e.metaKey) && (e.key === 'k' || e.key === 'K' || e.key === 'f' || e.key === 'F')) {
      e.preventDefault();
      const inp = $('searchInput');
      if (inp) { inp.focus(); inp.select(); }
      return;
    }
    if (e.key === 'Escape') {
      if (!$('contextMenu').hidden) { hideContextMenu(); return; }
      if (!$('modalMask').hidden) { closeModal(); return; }
      if (state.drawerOpen) { closeDrawer(); return; }
      if (state.view === 'search') { clearSearchInput(false); const inp = $('searchInput'); if (inp) inp.blur(); return; }
      if (document.activeElement === $('searchInput')) $('searchInput').blur();
      return;
    }
    if (e.key === 'Backspace' && !isTypingTarget(e.target) && state.view === 'dir' && state.listing && state.listing.parentPath && $('modalMask').hidden && !state.drawerOpen) {
      e.preventDefault();
      loadDirectory(state.currentRootId, state.listing.parentPath, { silent: false });
    }
  }

  // ---------------- 后端事件 ----------------

  function handleScanState(s) {
    if (!s || s.rootId == null) return;
    const r = findRoot(s.rootId);
    if (!r) { refreshRootsDebounced(60); return; }
    const wasScanning = !!r.scanning;
    r.scanning = !!s.scanning;
    r.scanDirs = s.dirs || 0;
    r.scanFiles = s.files || 0;
    r.scanBytes = s.bytes || 0;
    r.scanCurrent = s.current || '';
    if (wasScanning !== r.scanning) renderRoots();
    else patchRootScanDOM(r);
    renderScanBanner();
    renderWatchPill();
    updateScanningView(s);
    if (!r.scanning) {
      if (s.error) toast('「' + r.name + '」扫描失败：' + s.error, 'error', 4800);
      refreshRootsDebounced(40);
      if (state.view === 'dir' && state.currentRootId === s.rootId) scheduleDirRefresh(true);
      if (state.view === 'search') scheduleSearchRefresh();
      if (state.view === 'category') scheduleCategoryRefresh();
    }
  }

  function handleTreeChanged(ev) {
    if (!ev) return;
    if (state.view === 'dir' && state.currentRootId === ev.rootId) {
      const cur = state.currentPath;
      const paths = Array.isArray(ev.paths) ? ev.paths : [];
      const related = ev.reason === 'scan' || paths.length === 0 || paths.some(function (p) { return pathsRelated(cur, p); });
      if (related) {
        if (ev.reason === 'scan') scheduleDirRefresh(true);
        else scheduleDirIncrementalRefresh(false);
      }
    }
    if (state.view === 'search') scheduleSearchRefresh();
    if (state.view === 'category') scheduleCategoryRefresh();
    refreshRootsDebounced(140);
  }

  function handleActivityNew(batch) {
    if (!batch) return;
    const count = Number(batch.count) || 1;
    const delta = Number(batch.sizeDelta) || 0;
    state.unread += count;
    updateBadge();
    changeToastAccum.count += count;
    changeToastAccum.delta += delta;
    showChangeToast();
    if (state.drawerOpen) refreshActivities();
  }

  function registerEvents() {
    onEvent('scan:state', handleScanState);
    onEvent('roots:changed', function (payload) {
      if (Array.isArray(payload)) applyRoots(payload);
      else refreshRootsDebounced(20);
    });
    onEvent('tree:changed', handleTreeChanged);
    onEvent('activity:new', handleActivityNew);
  }

  // ---------------- 启动 ----------------

  function bindStaticUI() {
    $('searchIco').innerHTML = icon('search');
    $('activityIco').innerHTML = icon('activity');
    if ($('categoryIco')) $('categoryIco').innerHTML = icon('tag');
    $('btnCategories').addEventListener('click', openCategoryView);
    $('btnAddRoot').addEventListener('click', onAddRoot);
    $('btnSideAdd').addEventListener('click', onAddRoot);
    $('rootList').addEventListener('click', onRootListClick);
    $('btnActivity').addEventListener('click', function () {
      if (state.drawerOpen) closeDrawer(); else openDrawer();
    });
    $('drawerClose').addEventListener('click', closeDrawer);
    $('drawerMask').addEventListener('click', closeDrawer);
    $('searchInput').addEventListener('input', onSearchInput);
    $('searchClear').addEventListener('click', function () {
      clearSearchInput(false);
      const inp = $('searchInput');
      if (inp) inp.focus();
    });
    $('content').addEventListener('click', onContentClick);
    $('content').addEventListener('contextmenu', onContentContextMenu);
    $('content').addEventListener('input', onContentInput);
    $('content').addEventListener('change', onContentChange);
    $('contextMenu').addEventListener('click', onContextMenuClick);
    document.addEventListener('click', function (e) {
      if (e.target.closest && e.target.closest('#contextMenu')) return;
      hideContextMenu();
    });
    window.addEventListener('resize', hideContextMenu);
    window.addEventListener('scroll', hideContextMenu, true);
    $('drawerBody').addEventListener('click', onDrawerItemClick);
    document.addEventListener('keydown', onGlobalKeydown);
    renderSearchChrome();
  }

  async function boot() {
    bindStaticUI();
    registerEvents();
    const c = $('content');
    if (c) c.innerHTML = loadingShellHTML();
    let info = null;
    let roots = [];
    let acts = [];
    try {
      const results = await Promise.all([
        api('GetAppInfo'),
        api('ListRoots'),
        api('GetActivities', 150)
      ]);
      info = results[0] || {};
      roots = results[1] || [];
      acts = results[2] || [];
    } catch (e) {
      toast(normalizeErr(e), 'error', 6000);
    }
    state.info = info || {};
    state.roots = roots;
    state.activities = acts;
    const ver = $('verPill');
    if (ver) ver.textContent = 'v' + (state.info.version || '0.0.1');
    renderRoots();
    renderSideFoot();
    renderWatchPill();
    renderScanBanner();
    renderDrawer();
    updateBadge();
    if (state.info.initError) {
      renderEmpty('初始化失败：' + state.info.initError);
      toast(state.info.initError, 'error', 8000);
      return;
    }
    if (state.roots.length) {
      await selectRoot(state.roots[0].id, { clearSearch: true });
    } else {
      renderEmpty();
    }
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', boot);
  } else {
    boot();
  }
})();