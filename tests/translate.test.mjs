// translate.js 的回归测试：用极简 DOM 垫片在 Node 内置测试器里跑真实注入脚本。
// 运行：node --test tests/
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const translateJS = fs.readFileSync(path.join(root, 'assets/translate.js'), 'utf8');

function mergeDict() {
  const dir = path.join(root, 'assets');
  const files = fs.readdirSync(dir).filter((f) => /^dict-\d+\.json$/.test(f)).sort();
  const out = {};
  for (const f of files) Object.assign(out, JSON.parse(fs.readFileSync(path.join(dir, f), 'utf8')));
  return out;
}
const DICT = mergeDict();

class Node {
  constructor(type) { this.nodeType = type; this.parent = null; this.childNodes = []; }
  get parentElement() { return this.parent && this.parent.nodeType === 1 ? this.parent : null; }
  get isConnected() { return true; }
}
class Text extends Node {
  constructor(v) { super(3); this.nodeValue = v; }
}
class Element extends Node {
  constructor(tag, attrs = {}) { super(1); this.tagName = tag.toUpperCase(); this.attrs = { ...attrs }; }
  appendChild(n) { n.parent = this; this.childNodes.push(n); return n; }
  getAttribute(a) { return Object.prototype.hasOwnProperty.call(this.attrs, a) ? this.attrs[a] : null; }
  setAttribute(a, v) { this.attrs[a] = String(v); }
  closest(selector) {
    let cur = this;
    while (cur && cur.nodeType === 1) {
      for (const s of selector.split(',')) {
        if (matches(cur, s.trim())) return cur;
      }
      cur = cur.parent;
    }
    return null;
  }
}
function matches(el, sel) {
  if (sel.startsWith('.')) return String(el.attrs.class || '').split(' ').includes(sel.slice(1));
  if (sel.startsWith('[')) {
    const inner = sel.slice(1, -1);
    const [attr, rawVal] = inner.split('=');
    if (rawVal === undefined) return attr in el.attrs;
    return el.attrs[attr] === rawVal.replace(/^"|"$/g, '');
  }
  return el.tagName === sel.toUpperCase();
}
class TreeWalker {
  constructor(root) { this.stack = [...root.childNodes].reverse(); }
  nextNode() {
    const n = this.stack.pop();
    if (!n) return null;
    if (n.nodeType === 1) for (let i = n.childNodes.length - 1; i >= 0; i--) this.stack.push(n.childNodes[i]);
    return n;
  }
}

const el = (tag, attrs, ...children) => {
  const e = new Element(tag, attrs);
  for (const c of children) e.appendChild(typeof c === 'string' ? new Text(c) : c);
  return e;
};

function inject(...nodes) {
  const body = el('body', {}, ...nodes);
  const window = {};
  const sandbox = {
    window,
    document: { body, createTreeWalker: (rootEl) => new TreeWalker(rootEl) },
    NodeFilter: { SHOW_TEXT: 4, SHOW_ELEMENT: 1 },
    MutationObserver: class { observe() {} disconnect() {} },
    setInterval: () => 1,
    clearInterval: () => {},
    setTimeout: () => 1,
    clearTimeout: () => {},
  };
  vm.createContext(sandbox);
  vm.runInContext(`window.__CAPY_ZH_DICT = ${JSON.stringify(DICT)};\nwindow.__CAPY_ZH_VER = "test";`, sandbox);
  const result = vm.runInContext(translateJS, sandbox);
  const textOf = (node) => node.childNodes.map((c) => (c.nodeType === 3 ? c.nodeValue : '')).join('');
  return { window, body, result, textOf };
}

test('注入成功并加载全部词条', () => {
  const { result, window } = inject(el('div', {}, 'New thread'));
  assert.equal(result, 'installed:' + Object.keys(DICT).length);
  assert.equal(window.__CAPY_ZH_INSTALLED, undefined);
  assert.equal(window.__capyZhInstalled.dictSize, Object.keys(DICT).length);
});

test('词表精确匹配与大小写归一', () => {
  const a = el('div', {}, 'New thread');
  const b = el('div', {}, 'new thread');
  const c = el('div', {}, 'Settings');
  const { textOf } = inject(a, b, c);
  assert.equal(textOf(a), '新对话');
  assert.equal(textOf(b), '新对话');
  assert.equal(textOf(c), '设置');
});

test('动态规则：计数、相对时间、日期、快捷键句', () => {
  const nodes = [
    '12 threads', '3m ago', '(Recommended)', 'Settings:',
    'Dec 23, 10:27 PM', 'Nov 24 – Dec 23', 'Wednesday, Dec 24, 2025 (Asia/Shanghai), 0 touches',
    'Jump to sidebar thread 1–9', 'Threads from Slack, Desktop app', 'Edit shortcut for Open settings',
    'Everyone at Acme', 'Paired device · Mac Pro', 'Machine, Mac Pro, worktree', 'Thread usage, 13M tokens',
    '171.8K of 400K token budget used, 43%', '#1 merged', 'Preview Image #2', 'Open Image #2: image.png',
    'Jump to message: User message',
  ].map((t) => el('div', {}, t));
  const { textOf } = inject(...nodes);
  const got = nodes.map(textOf);
  assert.deepEqual(got, [
    '12 个对话', '3 分钟前', '（推荐）', '设置：',
    '12 月 23 日 22:27', '11 月 24 日 – 12 月 23 日', '周三，2025 年 12 月 24 日（Asia/Shanghai），0 次触碰',
    '跳到侧边栏第 1–9 个对话', '来自Slack的对话，桌面应用', '编辑「打开设置」的快捷键',
    'Acme 的所有人', '已配对设备 · Mac Pro', '机器：Mac Pro，工作树', '对话用量，13M 个令牌',
    '已用 171.8K / 400K 令牌预算（43%）', '#1 已合并', '预览图片 2', '打开图片 2：image.png',
    '跳到消息：用户消息',
  ]);
});

test('正文、代码、输入框不翻译', () => {
  const ta = el('textarea', {}, 'New thread');
  const code = el('code', {}, 'const a = "New thread"');
  const pre = el('pre', {}, 'New thread');
  const prose = el('div', { class: 'prose' }, 'New thread');
  const { textOf } = inject(ta, code, pre, prose);
  assert.equal(textOf(ta), 'New thread');
  assert.equal(textOf(code), 'const a = "New thread"');
  assert.equal(textOf(pre), 'New thread');
  assert.equal(textOf(prose), 'New thread');
});

test('属性（aria-label / title / placeholder）同步翻译', () => {
  const btn = el('button', { 'aria-label': 'New thread', title: 'Settings' }, 'OK');
  const input = el('input', { placeholder: 'New thread' });
  inject(btn, input);
  assert.equal(btn.attrs['aria-label'], '新对话');
  assert.equal(btn.attrs.title, '设置');
  assert.equal(input.attrs.placeholder, '新对话');
});

test('一键恢复英文并可重新注入', () => {
  const div = el('div', {}, 'New thread');
  const btn = el('button', { 'aria-label': 'New thread' }, 'Cancel');
  const { window, textOf } = inject(div, btn);
  assert.equal(textOf(div), '新对话');
  assert.equal(btn.attrs['aria-label'], '新对话');
  assert.equal(window.__capyZhRestore(), 'restored');
  assert.equal(textOf(div), 'New thread');
  assert.equal(btn.attrs['aria-label'], 'New thread');
  assert.equal(window.__capyZhInstalled, null);
});
