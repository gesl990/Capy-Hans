/* Capy 简体中文实时注入脚本（由 capy-hans 通过 CDP 注入，不修改任何应用文件） */
(() => {
  const DICT = window.__CAPY_ZH_DICT || {};
  const VER = window.__CAPY_ZH_VER || '0';
  if (!DICT || !Object.keys(DICT).length) return 'no-dict';
  if (window.__capyZhInstalled && window.__capyZhInstalled.ver === VER) return 'already';
  // 词表更新后重新扇描：先撤掉旧观察器
  if (window.__capyZhObs) { try { window.__capyZhObs.disconnect(); } catch (e) {} }

  // 只翻译界面元素，缝不碊输入区、代码、正文
  const SKIP = 'textarea,input,pre,code,kbd,samp,[contenteditable],[role="textbox"],.prose,.markdown,[data-capy-no-translate]';

  const lookup = (key) => Object.prototype.hasOwnProperty.call(DICT, key) ? DICT[key] : null;

  function shouldSkip(node) {
    const el = node.nodeType === 1 ? node : node.parentElement;
    if (!el) return true;
    if (el.closest(SKIP)) return true;
    const tag = el.tagName;
    if (tag === 'SCRIPT' || tag === 'STYLE' || tag === 'TITLE' && false) return true;
    return false;
  }

  function trText(node) {
    const raw = node.nodeValue;
    if (!raw) return;
    const key = raw.trim();
    if (!key || key.length > 90) return;
    if (!/[A-Za-z]/.test(key)) return;
    const hit = lookup(key);
    if (!hit || hit === key) return;
    const lead = raw.match(/^\s*/)[0];
    const tail = raw.match(/\s*$/)[0];
    node.nodeValue = lead + hit + tail;
  }

  const ATTRS = ['aria-label', 'title', 'placeholder'];
  function trAttrs(el) {
    if (el.nodeType !== 1) return;
    for (const a of ATTRS) {
      const v = el.getAttribute && el.getAttribute(a);
      if (!v) continue;
      const hit = lookup(v.trim());
      if (hit && hit !== v) el.setAttribute(a, hit);
    }
  }

  function translateTree(root) {
    if (root.nodeType === 3) {
      if (!shouldSkip(root)) trText(root);
      return;
    }
    if (root.nodeType !== 1) return;
    if (shouldSkip(root)) return;
    trAttrs(root);
    const w = document.createTreeWalker(root, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT);
    let n;
    let guard = 0;
    while ((n = w.nextNode()) && guard++ < 20000) {
      if (n.nodeType === 3) { if (!shouldSkip(n)) trText(n); }
      else trAttrs(n);
    }
  }

  let pending = new Set();
  let scheduled = false;
  function flush() {
    scheduled = false;
    for (const n of pending) {
      try {
        if (n.isConnected) translateTree(n.nodeType === 3 ? n : n);
      } catch (e) {}
    }
    pending.clear();
  }

  const obs = new MutationObserver((muts) => {
    for (const m of muts) {
      if (m.type === 'characterData') pending.add(m.target);
      else if (m.type === 'attributes') pending.add(m.target);
      else for (const n of m.addedNodes) pending.add(n);
    }
    if (pending.size && !scheduled) { scheduled = true; requestAnimationFrame(flush); }
  });

  translateTree(document.body);
  obs.observe(document.body, {
    childList: true,
    subtree: true,
    characterData: true,
    attributes: true,
    attributeFilter: ATTRS,
  });

  window.__capyZhObs = obs;
  window.__capyZhInstalled = { ver: VER, dictSize: Object.keys(DICT).length, at: Date.now() };
  window.__capyZhTranslate = () => translateTree(document.body);
  return 'installed:' + Object.keys(DICT).length;
})()
