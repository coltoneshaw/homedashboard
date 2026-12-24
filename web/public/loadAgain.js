// The net under the app: a wall whose app never draws loads itself again. The
// app's script can fail to arrive whole (cut off, stalled, a 502 from a proxy,
// a page of HTML in its place) and then nothing on the page runs to notice:
// the screen stays the bare ground for good. This file runs before the app,
// so it is there when the app is not.
//
// A classic script on purpose, in old syntax, like fallback.js beside it: the
// server lets the page run only scripts it serves itself, so it is a file, not
// inline in index.html.
//
// Three things start it: the app's script fails to load, it loads but did not
// run to its end (below), or the app has not marked itself drawn (data-drawn on <html>, set once by main.tsx after its
// first commit) DRAWN_WITHIN after this file ran. Then the ground says
// "Loading again in N", and at zero it asks the server's health. Only an ok
// answer reloads the page; until then it says "Waiting for the server" and asks
// again every ten seconds. Each reload in a row waits longer (10 s, 30 s,
// 2 min, then every 5 min), counted in sessionStorage, so it can never loop
// fast. A page that draws forgets the count.
(function () {
  var TRIES_KEY = 'wall.loadAgainTries';
  // Kept by the app (lib/drawn.ts) once it has drawn in this browser.
  var DREW_KEY = 'wall.drew';
  // Set by the last statement of the built entry script (lib/wholeMark.ts).
  var WHOLE = 'data-whole';
  var WAITS = [10, 30, 120, 300];
  var DRAWN_WITHIN = 30000;
  var ASK_AGAIN = 10000;
  var ASK_FOR_AT_MOST = 8000;

  var html = document.documentElement;
  var box = document.getElementById('load-again');
  var words = document.getElementById('load-again-words');
  // What a screen reader hears: the phase, once, not every second of the count.
  var said = document.getElementById('load-again-said');
  var tooOld = document.getElementById('too-old');
  if (!box || !words || !said) return;

  var isStarted = false;
  // Started because the app's script did not parse, on a browser that drew before.
  var isSyntaxStart = false;
  var timers = [];

  function isDrawn() {
    return html.hasAttribute('data-drawn');
  }

  function tries() {
    try {
      var kept = Number(sessionStorage.getItem(TRIES_KEY));
      var count = kept > 0 && kept < 1000 ? Math.floor(kept) : 0;
      // Written back: a tab that reads but will not keep (full, or a policy)
      // cannot count either, and must not start over at 10 s each time.
      sessionStorage.setItem(TRIES_KEY, String(count));
      if (count === 0) sessionStorage.removeItem(TRIES_KEY);
      return count;
    } catch (error) {
      // A tab that keeps nothing cannot count, so it always waits the longest.
      return WAITS.length - 1;
    }
  }

  function spendTry() {
    try {
      sessionStorage.setItem(TRIES_KEY, String(tries() + 1));
    } catch (error) {
      // Counted as the longest wait already.
    }
  }

  function forget() {
    try {
      sessionStorage.removeItem(TRIES_KEY);
    } catch (error) {
      // Nothing was kept.
    }
  }

  function later(run, ms) {
    timers.push(setTimeout(run, ms));
  }

  function stop() {
    for (var i = 0; i < timers.length; i++) clearTimeout(timers[i]);
    timers = [];
    box.hidden = true;
  }

  function say(text, phase) {
    words.textContent = text;
    if (said.textContent !== phase) said.textContent = phase;
    box.hidden = false;
  }

  // The too-old block says why this browser shows nothing; loading again would not help.
  function isTooOld() {
    return Boolean(tooOld && tooOld.parentNode && !tooOld.hidden);
  }

  function hasDrawnBefore() {
    try {
      return localStorage.getItem(DREW_KEY) === '1';
    } catch (error) {
      return false;
    }
  }

  function askHealth(answer) {
    var isDone = false;
    function once(isUp) {
      if (isDone) return;
      isDone = true;
      answer(isUp);
    }
    later(function () {
      once(false);
    }, ASK_FOR_AT_MOST);
    try {
      fetch('/api/v1/health', { cache: 'no-store', credentials: 'same-origin' })
        .then(function (response) {
          if (!response.ok) return once(false);
          return response.json().then(function (body) {
            once(Boolean(body) && body.status === 'ok');
          });
        })
        .catch(function () {
          once(false);
        });
    } catch (error) {
      once(false);
    }
  }

  function ask() {
    if (isDrawn()) return stop();
    askHealth(function (isUp) {
      if (isDrawn()) return stop();
      if (isUp) {
        spendTry();
        location.reload();
        return;
      }
      say('Waiting for the server', 'Waiting for the server');
      later(ask, ASK_AGAIN);
    });
  }

  function countDown(left) {
    if (isDrawn()) return stop();
    if (left <= 0) return ask();
    say('Loading again in ' + left, 'Loading again');
    later(function () {
      countDown(left - 1);
    }, 1000);
  }

  // A script that keeps failing to parse, on a browser that drew an older
  // build, may be a proxy that keeps cutting it, or a browser this release
  // made too old: nobody can tell which. At the longest wait a line under the
  // words says so, and what to use if it is the browser.
  function showMaybeOld() {
    var old = document.getElementById('load-again-old');
    if (old) old.hidden = false;
  }

  function start() {
    if (isStarted || isDrawn() || isTooOld()) return;
    isStarted = true;
    var count = tries();
    if (isSyntaxStart && count >= WAITS.length - 1) showMaybeOld();
    countDown(WAITS[Math.min(count, WAITS.length - 1)]);
  }

  // The app's own script failed to load: a cut or stalled download, an error
  // status, or a page that is not a script. A load error does not bubble, so
  // it is heard on the way down.
  window.addEventListener(
    'error',
    function (event) {
      var target = event.target;
      if (target && target.tagName === 'SCRIPT' && target.type === 'module') start();
    },
    true,
  );

  // The app's own built script, by address: this site, under /assets/. The dev
  // server's script is elsewhere and has no mark.
  function isOwnEntry(address) {
    var link = document.createElement('a');
    link.href = address || '';
    return link.host === location.host && link.pathname.indexOf('/assets/') === 0;
  }

  // The app's script loaded but did not run to its end: the build's last
  // statement marks <html> whole, and a module's load comes after its last
  // statement. Cut short where it still parses (no error at all), or it threw
  // on the way. It will never draw, so the ladder starts now, not after
  // DRAWN_WITHIN, with the same waits and the same health ask before each
  // reload. Only our own entry script is judged: chunks the app loads later
  // are not script elements. A load does not bubble and never reaches the
  // window, so it is heard on the document, on the way down.
  document.addEventListener(
    'load',
    function (event) {
      var target = event.target;
      if (!target || target.tagName !== 'SCRIPT' || target.type !== 'module') return;
      if (!isOwnEntry(target.src) || html.hasAttribute(WHOLE)) return;
      start();
    },
    true,
  );

  // The app's script did not parse, and fallback.js showed the too-old block
  // for it. A script cut short looks just like that. A browser that has drawn
  // the app before is not too old: it is a failed load, the whole ladder, for
  // as long as it takes. One that never has gets one reload; if the script
  // does not parse then either, the too-old block stays. Heard after
  // fallback.js, which listens first.
  window.addEventListener('error', function () {
    if (isDrawn() || !tooOld || tooOld.getAttribute('data-why') !== 'syntax') return;
    // Another one while the words are up: the block stays hidden under them,
    // so a screen reader does not reach both.
    if (isStarted) {
      if (isSyntaxStart) tooOld.hidden = true;
      return;
    }
    if (!hasDrawnBefore() && tries() > 0) return;
    tooOld.hidden = true;
    isSyntaxStart = true;
    start();
  });

  later(start, DRAWN_WITHIN);

  // The app drew: the count starts again, and any words go.
  if (typeof MutationObserver === 'function') {
    var watcher = new MutationObserver(function () {
      if (!isDrawn()) return;
      forget();
      isStarted = true;
      stop();
      watcher.disconnect();
    });
    watcher.observe(html, { attributes: true, attributeFilter: ['data-drawn'] });
  }
})();
