// What a browser too old for the wall shows instead of a blank page. A classic
// script on purpose: no modules, no new syntax, so the oldest browser can run it.
// It sits beside the app and is loaded before it. The server only lets the page
// run scripts it serves itself, so this is a file, not inline.
//
// The block in index.html stays hidden. It is shown when the browser lacks
// something the app needs, when the app's script fails to parse, or when the
// app has not drawn anything long after the page loaded. It goes away the moment
// the app draws.
(function () {
  var block = document.getElementById('too-old');
  var root = document.getElementById('root');
  if (!block || !root) return;

  // The nomodule copy of this script runs only in a browser with no module support.
  var script = document.currentScript;
  var noModules = Boolean(script && script.hasAttribute('nomodule'));

  function drawn() {
    return root.firstChild !== null;
  }

  function show() {
    if (!drawn()) block.hidden = false;
  }

  if (typeof MutationObserver === 'function') {
    var watcher = new MutationObserver(function () {
      if (!drawn()) return;
      if (block.parentNode) block.parentNode.removeChild(block);
      watcher.disconnect();
    });
    watcher.observe(root, { childList: true });
  }

  var lacks =
    noModules ||
    !window.Promise ||
    !window.fetch ||
    !window.ResizeObserver ||
    !('noModule' in document.createElement('script'));
  if (lacks) show();

  // The app's script does not parse in this browser: it never runs, and the page stays empty.
  window.addEventListener('error', function (event) {
    var error = event.error;
    var said = (error && error.name ? error.name : '') + ' ' + (event.message || '');
    if (/SyntaxError/.test(said)) show();
  });

  // The last resort: the page finished loading and the app drew nothing in 20 seconds.
  window.addEventListener('load', function () {
    window.setTimeout(show, 20000);
  });
})();
