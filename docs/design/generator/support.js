// Stand-in for the canvas runtime (the artifact's dc-runtime.js), for screenshots only.
// It covers what the V2 boards use: <helmet>, {{ path }} slots in text and attributes,
// onClick handlers, <sc-for list as> and <sc-if value>, and a DCLogic class with
// state, setState and renderVals. Copy it next to the boards as support.js.
(function () {
  class DCLogic {
    constructor(props) { this.props = props || {}; this.state = this.state || {}; }
    setState(patch) {
      const next = typeof patch === 'function' ? patch(this.state) : patch;
      this.state = Object.assign({}, this.state, next);
      if (this.__render) this.__render();
    }
    renderVals() { return {}; }
  }
  window.DCLogic = DCLogic;

  const SLOT = /\{\{\s*([^}]+?)\s*\}\}/g;
  const lookup = (scope, path) => path.split('.').reduce((o, k) => (o == null ? undefined : o[k]), scope);
  const only = (s) => { const m = /^\s*\{\{\s*([^}]+?)\s*\}\}\s*$/.exec(s); return m ? m[1] : null; };
  const fill = (s, scope) => s.replace(SLOT, (_, p) => { const v = lookup(scope, p); return v == null || v === false ? '' : String(v); });

  function build(node, scope, out) {
    if (node.nodeType === 3) { out.appendChild(document.createTextNode(fill(node.nodeValue, scope))); return; }
    if (node.nodeType !== 1) return;
    const tag = node.tagName.toLowerCase();
    if (tag === 'sc-for') {
      const list = lookup(scope, only(node.getAttribute('list')) || '') || [];
      const as = node.getAttribute('as') || 'item';
      list.forEach((item, i) => {
        const inner = Object.assign({}, scope, { [as]: item, index: i });
        node.childNodes.forEach((c) => build(c, inner, out));
      });
      return;
    }
    if (tag === 'sc-if') {
      const v = lookup(scope, only(node.getAttribute('value')) || '');
      if (v) node.childNodes.forEach((c) => build(c, scope, out));
      return;
    }
    const el = node.namespaceURI === 'http://www.w3.org/2000/svg'
      ? document.createElementNS(node.namespaceURI, node.tagName)
      : document.createElement(node.tagName);
    for (const a of Array.from(node.attributes)) {
      if (/^on[A-Z]/.test(a.name) || /^on[a-z]/.test(a.name) && only(a.value)) {
        const fn = lookup(scope, only(a.value) || '');
        if (typeof fn === 'function') el.addEventListener(a.name.slice(2).toLowerCase(), fn);
        continue;
      }
      el.setAttribute(a.name, fill(a.value, scope));
    }
    const src = tag === 'template' ? node.content : node;
    src.childNodes.forEach((c) => build(c, scope, el));
    out.appendChild(el);
  }

  function start() {
    const host = document.querySelector('x-dc');
    if (!host) return;
    const helmet = host.querySelector('helmet');
    if (helmet) { Array.from(helmet.childNodes).forEach((n) => document.head.appendChild(n)); helmet.remove(); }
    const tpl = document.createElement('template');
    tpl.innerHTML = host.innerHTML;
    const script = document.querySelector('script[data-dc-script]');
    let props = {};
    let Comp = DCLogic;
    if (script) {
      try { props = JSON.parse(script.getAttribute('data-props') || '{}'); } catch (e) { props = {}; }
      Comp = new Function('DCLogic', script.textContent + '\n;return typeof Component !== "undefined" ? Component : DCLogic;')(DCLogic);
    }
    const inst = new Comp(props);
    inst.__render = () => {
      const scope = Object.assign({}, props, inst.state, inst.renderVals());
      const frag = document.createDocumentFragment();
      tpl.content.childNodes.forEach((c) => build(c, scope, frag));
      host.replaceChildren(frag);
    };
    inst.__render();
    window.__dc = inst;
  }
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start); else start();
})();
