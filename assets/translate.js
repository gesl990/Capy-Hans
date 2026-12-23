/* Capy 简体中文实时注入脚本（由 capy-hans 通过 CDP 注入，不修改任何应用文件） */
(() => {
  const DICT = window.__CAPY_ZH_DICT || {};
  const VER = window.__CAPY_ZH_VER || '0';
  if (!DICT || !Object.keys(DICT).length) return 'no-dict';
  if (window.__capyZhInstalled && window.__capyZhInstalled.ver === VER) return 'already';
  // 词表变了就重扫：先断开旧观察器与兜底定时器
  if (window.__capyZhObs) { try { window.__capyZhObs.disconnect(); } catch (e) {} }
  if (window.__capyZhTimer) { try { clearInterval(window.__capyZhTimer); } catch (e) {} }

  // 只翻界面文本，不动输入区、代码、正文
  const SKIP = 'textarea,input,pre,code,kbd,samp,[contenteditable],[role="textbox"],.prose,.markdown,[data-capy-no-translate]';

  // 记录被改过的文本/属性原值，支持随时一键恢复英文
  const ORIG_TEXT = new Map();
  const ORIG_ATTR = new Map();

  // 小写索引：处理大小写不一致的同一文案
  const LOWER = new Map();
  for (const k of Object.keys(DICT)) {
    const low = k.toLowerCase();
    if (!LOWER.has(low)) LOWER.set(low, DICT[k]);
    else if (LOWER.get(low) !== DICT[k]) LOWER.set(low, null);
  }

  const MONTHS = ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'];

  // 带数字/时间的动态文案
  const RULES = [
    [/^(\d[\d,]*)\s+threads?$/i, (m) => `${m[1]} 个对话`],
    [/^(\d[\d,]*)\s+files?$/i, (m) => `${m[1]} 个文件`],
    [/^(\d[\d,]*)\s+folders?$/i, (m) => `${m[1]} 个文件夹`],
    [/^(\d[\d,]*)\s+issues?$/i, (m) => `${m[1]} 个议题`],
    [/^(\d[\d,]*)\s+pull requests?$/i, (m) => `${m[1]} 个拉取请求`],
    [/^(\d[\d,]*)\s+members?$/i, (m) => `${m[1]} 位成员`],
    [/^(\d[\d,]*)\s+credits?$/i, (m) => `${m[1]} 点`],
    [/^(\d[\d,]*)\s+models?$/i, (m) => `${m[1]} 个模型`],
    [/^(\d[\d,]*)\s+tokens?$/i, (m) => `${m[1]} 个令牌`],
    [/^(\d[\d,]*)\s+commits?$/i, (m) => `${m[1]} 次提交`],
    [/^(\d[\d,]*)\s+changes?$/i, (m) => `${m[1]} 处改动`],
    [/^(\d[\d,]*)\s+repositories$/i, (m) => `${m[1]} 个代码仓库`],
    [/^(\d[\d,]*)\s+results?$/i, (m) => `${m[1]} 条结果`],
    [/^just now$/i, () => '刚刚'],
    [/^(\d+)\s*m ago$/i, (m) => `${m[1]} 分钟前`],
    [/^(\d+)\s*h ago$/i, (m) => `${m[1]} 小时前`],
    [/^(\d+)\s*d ago$/i, (m) => `${m[1]} 天前`],
    [/^(\d+)\s*(min|mins|minutes?)$/i, (m) => `${m[1]} 分钟`],
    [/^(\d+)\s*(h|hr|hrs|hours?)$/i, (m) => `${m[1]} 小时`],
    [/^(\d+)\s*(s|sec|secs|seconds?)$/i, (m) => `${m[1]} 秒`],
    [/^(\d+) of (\d+) (GB|MB|TB)$/i, (m) => `${m[1]} / ${m[2]} ${m[3]}`],
    [/^(\d+) active members?$/i, (m) => `${m[1]} 位活跃成员`],
    [/^(\d+) more to unlock$/i, (m) => `还需 ${m[1]} 个解锁`],
    [/^(\d+)% read from cache$/i, (m) => `${m[1]}% 来自缓存`],
    [/^Jump to sidebar thread (\d)[-\u2013\u2014](\d)$/i, (m) => `跳到侧边栏第 ${m[1]}–${m[2]} 个对话`],
    [/^(\d+h) vs last period$/i, (m) => `较上周期 ${m[1]}`],
    [/^(\d[\d,]*%)? ?vs last period$/i, (m) => `较上周期 ${m[1] || ''}`.trim()],
    [/^(\d[\d,]*) vs last period$/i, (m) => `较上周期 ${m[1]}`],
    [/^Sort by (.+), (ascending|descending)$/i, (m) => `按${m[1]}${m[2].toLowerCase() === 'ascending' ? '升序' : '降序'}排序`],
    [/^([A-Z][a-z]{2}) (\d{1,2}), (\d{1,2}):(\d{2}) (AM|PM)$/, (m) => {
      const mon = ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'].indexOf(m[1]) + 1;
      let h = parseInt(m[3], 10) % 12;
      if (m[5] === 'PM') h += 12;
      return `${mon} 月 ${parseInt(m[2], 10)} 日 ${h}:${m[4]}`;
    }],
    [/^Jump to tab (\d)[-\u2013\u2014](\d)$/i, (m) => `跳到标签页 ${m[1]}–${m[2]}`],
    [/^Switch to favorite model (\d)[-\u2013\u2014](\d)$/i, (m) => `切换到常用模型 ${m[1]}–${m[2]}`],
    [/^(\d[\d.]*)\s*\/\s*(\d[\d.]*)\s*(GB|MB|TB)$/i, (m) => `${m[1]} / ${m[2]} ${m[3]}`],
    [/^(\d[\d,]*)\s+touches? in (\d+) days?$/i, (m) => `${m[2]} 天内 ${m[1]} 次触碰`],
    [/^touches in (\d+) days?$/i, (m) => `${m[1]} 天内的触碰`],
    [/^Email a receipt to (.+) after each payment$/i, (m) => `每次付款后把收据发送到 ${m[1]}`],
    [/^Everyone at (.+)$/i, (m) => `${fromDict(m[1]) || m[1]} 的所有人`],
    [/^(Mon|Tue|Wed|Thu|Fri|Sat|Sun)[a-z]*, ([A-Z][a-z]{2}) (\d{1,2}), (\d{4}) \(([^)]+)\), (\d[\d,]*) touches?$/i, (m) => {
      const wd = { mon: '周一', tue: '周二', wed: '周三', thu: '周四', fri: '周五', sat: '周六', sun: '周日' }[m[1].slice(0, 3).toLowerCase()];
      const mm = MONTHS.indexOf(m[2]) + 1;
      return `${wd}，${m[4]} 年 ${mm} 月 ${parseInt(m[3], 10)} 日（${m[5]}），${m[6]} 次触碰`;
    }],
    [/^([A-Z][a-z]{2}) (\d{1,2}), (\d{1,2}):(\d{2}) (AM|PM) GMT([+-]\d+(?::\d+)?)$/, (m) => {
      const mm = MONTHS.indexOf(m[1]) + 1;
      let h = parseInt(m[3], 10) % 12;
      if (m[5] === 'PM') h += 12;
      return `${mm} 月 ${parseInt(m[2], 10)} 日 ${h}:${m[4]} GMT${m[6]}`;
    }],
    [/^([A-Z][a-z]{2}) (\d{1,2}) ?[\u2013\u2014-] ?([A-Z][a-z]{2}) (\d{1,2})$/, (m) => {
      return `${MONTHS.indexOf(m[1]) + 1} 月 ${parseInt(m[2], 10)} 日 – ${MONTHS.indexOf(m[3]) + 1} 月 ${parseInt(m[4], 10)} 日`;
    }],
    [/^([A-Z][a-z]{2}) (\d{4})$/, (m) => `${m[2]} 年 ${MONTHS.indexOf(m[1]) + 1} 月`],
    [/^Paired device · (.+)$/, (m) => `已配对设备 · ${fromDict(m[1]) || m[1]}`],
    [/^Machine, (.+), worktree$/, (m) => `机器：${fromDict(m[1]) || m[1]}，工作树`],
    [/^(.+), worktree$/, (m) => `${fromDict(m[1]) || m[1]}，工作树`],
    [/^Thread usage, (.+) tokens$/, (m) => `对话用量，${m[1]} 个令牌`],
    [/^(.+) of (.+) token budget used, (\d+)%$/, (m) => `已用 ${m[1]} / ${m[2]} 令牌预算（${m[3]}%）`],
    [/^#(\d+) merged$/, (m) => `#${m[1]} 已合并`],
    [/^Preview Image #?(\d+)$/i, (m) => `预览图片 ${m[1]}`],
    [/^Open Image #?(\d+): (.+)$/i, (m) => `打开图片 ${m[1]}：${m[2]}`],
    [/^Image #(\d+)$/, (m) => `图片 #${m[1]}`],
    [/^Jump to message: (.+)$/, (m) => `跳到消息：${fromDict(m[1]) || m[1]}`],
  ];

  // 组合式文案：把 "A, B" 拆开分别翻译
  function compose(key) {
    const parts = key.split(', ');
    if (parts.length < 2 || parts.length > 3) return null;
    const out = [];
    for (const p of parts) {
      const seg = p.trim();
      const direct = fromDict(seg);
      if (direct) { out.push(direct); continue; }
      const pref = seg.match(/^(?:(?:Threads|Issues|Pull requests|Automations) from )(.+)$/i);
      if (pref) {
        const inner = fromDict(pref[1].trim()) || pref[1].trim();
        out.push(`来自${inner}的${/^issues/i.test(seg) ? '议题' : /^pull requests/i.test(seg) ? '拉取请求' : /^automations/i.test(seg) ? '自动化' : '对话'}`);
        continue;
      }
      return null;
    }
    return out.join('，');
  }

  const SHORTCUT_EDIT = /^Edit shortcut for (.+)$/;
  const SHORTCUT_ACT = /^Actions for (.+)$/;

  const TRAIL = /(:|\u2026|\.\.\.|\.)$/;

  function fromDict(key) {
    if (Object.prototype.hasOwnProperty.call(DICT, key)) return DICT[key];
    const low = key.toLowerCase();
    if (LOWER.has(low) && LOWER.get(low) != null) return LOWER.get(low);
    return null;
  }

  function lookup(raw) {
    // 折叠换行与连续空格：多行文案在 DOM 里会带换行缩进
    const key = String(raw).replace(/\s+/g, ' ').trim();
    if (!key) return null;
    let hit = fromDict(key);
    if (hit) return hit;

    // 结尾带冒号/省略号/句点：拆开后保留标点
    const m = key.match(TRAIL);
    if (m) {
      const core = key.slice(0, -m[1].length).trim();
      const inner = fromDict(core);
      if (inner) return inner + (m[1] === ':' ? '：' : m[1]);
    }

    // 整串被括号包住：(Recommended) -> （推荐）
    const p = key.match(/^\((.*)\)$/);
    if (p) {
      const inner = fromDict(p[1].trim());
      if (inner) return `（${inner}）`;
    }

    for (const [re, fn] of RULES) {
      const r = key.match(re);
      if (r) return fn(r);
    }

    // 快捷键编辑器里的通用句式
    let sc = key.match(SHORTCUT_EDIT);
    if (sc) {
      const name = fromDict(sc[1].trim()) || sc[1].trim();
      return `编辑「${name}」的快捷键`;
    }
    sc = key.match(SHORTCUT_ACT);
    if (sc) {
      const name = fromDict(sc[1].trim()) || sc[1].trim();
      return `「${name}」可执行的操作`;
    }

    // 组合式文案，例如 "Threads from Slack, Desktop app"
    const composed = compose(key);
    if (composed) return composed;

    // 末尾问号换成中文问号
    if (/\?$/.test(key)) {
      const inner = fromDict(key.slice(0, -1).trim());
      if (inner) return inner + '？';
    }
    return null;
  }

  function shouldSkip(node) {
    const el = node.nodeType === 1 ? node : node.parentElement;
    if (!el) return true;
    if (el.closest(SKIP)) return true;
    const tag = el.tagName;
    if (tag === 'SCRIPT' || tag === 'STYLE') return true;
    return false;
  }

  function trText(node) {
    const raw = node.nodeValue;
    if (!raw) return;
    const key = raw.trim();
    if (!key || key.length > 400) return;
    if (!/[A-Za-z]/.test(key)) return;
    const hit = lookup(key);
    if (!hit || hit === key) return;
    const lead = raw.match(/^\s*/)[0];
    const tail = raw.match(/\s*$/)[0];
    if (!ORIG_TEXT.has(node)) ORIG_TEXT.set(node, raw);
    node.nodeValue = lead + hit + tail;
  }

  const ATTRS = ['aria-label', 'title', 'placeholder', 'alt'];
  function trAttrs(el) {
    if (el.nodeType !== 1) return;
    let saved = ORIG_ATTR.get(el);
    for (const a of ATTRS) {
      const v = el.getAttribute && el.getAttribute(a);
      if (!v) continue;
      const hit = lookup(v);
      if (hit && hit !== v) {
        if (!saved) { saved = {}; ORIG_ATTR.set(el, saved); }
        if (!(a in saved)) saved[a] = v;
        el.setAttribute(a, hit);
      }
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
      try { if (n.isConnected) translateTree(n); } catch (e) {}
    }
    pending.clear();
  }

  const obs = new MutationObserver((muts) => {
    for (const m of muts) {
      if (m.type === 'characterData') pending.add(m.target);
      else if (m.type === 'attributes') pending.add(m.target);
      else for (const n of m.addedNodes) pending.add(n);
    }
    if (pending.size && !scheduled) { scheduled = true; setTimeout(flush, 16); }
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
  // 兜底：窗口在后台时 rAF 会被节流，定时全量补扫一次
  const timer = setInterval(() => {
    try { translateTree(document.body); } catch (e) {}
  }, 4000);
  window.__capyZhTimer = timer;
  window.__capyZhInstalled = { ver: VER, dictSize: Object.keys(DICT).length, at: Date.now() };
  window.__capyZhTranslate = () => translateTree(document.body);
  window.__capyZhRestore = () => {
    try { obs.disconnect(); } catch (e) {}
    clearInterval(timer);
    for (const [node, raw] of ORIG_TEXT) {
      try { node.nodeValue = raw; } catch (e) {}
    }
    for (const [el, attrs] of ORIG_ATTR) {
      try { for (const a of Object.keys(attrs)) el.setAttribute(a, attrs[a]); } catch (e) {}
    }
    ORIG_TEXT.clear();
    ORIG_ATTR.clear();
    window.__capyZhObs = null;
    window.__capyZhTimer = null;
    window.__capyZhInstalled = null;
    return 'restored';
  };
  return 'installed:' + Object.keys(DICT).length;
})()
