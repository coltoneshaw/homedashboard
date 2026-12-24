// What a browser too old for the wall shows instead of a blank page. A classic
// script on purpose: no modules, no new syntax, so the oldest browser can run it.
// It sits beside the app and is loaded before it. The server only lets the page
// run scripts it serves itself, so this is a file, not inline.
//
// The block in index.html stays hidden. It is shown only on evidence about the
// browser: it lacks something the app needs, or the app's script does not parse.
// A page that stays empty for any other reason (a slow network, a server that is
// down) is not this message. The block goes away the moment the app draws.
//
// index.html loads this file twice, as a plain script and as a nomodule script.
// A browser with modules runs only the first. One without them runs both, and
// the second finds the first's mark on the block and only shows it.
(function () {
  var block = document.getElementById('too-old');
  var root = document.getElementById('root');
  if (!block || !root) return;

  function drawn() {
    return root.firstChild !== null;
  }

  // Why the block shows, for loadAgain.js: 'lacks' (the browser lacks
  // something, for good) or 'syntax' (the app's script did not parse, which a
  // script cut short looks like too).
  function show(why) {
    if (drawn()) return;
    block.setAttribute('data-why', why);
    block.hidden = false;
  }

  // The nomodule copy of this script runs only in a browser with no module support.
  var script = document.currentScript;
  var noModules = Boolean(script && script.hasAttribute('nomodule'));

  if (block.hasAttribute('data-watching')) {
    if (noModules) show('lacks');
    return;
  }
  block.setAttribute('data-watching', '');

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
  if (lacks) show('lacks');

  // Whether an error came from the app's own script: this site, under /assets/.
  function isOwnScript(address) {
    if (!address) return false;
    var link = document.createElement('a');
    link.href = address;
    return link.host === location.host && link.pathname.indexOf('/assets/') === 0;
  }

  // The app's script does not parse in this browser: it never runs, and the page stays empty.
  window.addEventListener('error', function (event) {
    var error = event.error;
    var said = (error && error.name ? error.name : '') + ' ' + (event.message || '');
    if (!/SyntaxError/.test(said) || !isOwnScript(event.filename)) return;
    if (block.getAttribute('data-why') !== 'lacks') show('syntax');
  });
})();
