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
// Two things start it: the app's script fails to load, or the app has not
// marked itself drawn (data-drawn on <html>, set once by main.tsx after its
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
  // build, may be a browser this release made too old: at the longest wait,
  // the too-old lines show under the words too, so the screen says why.
  function showWhyToo() {
    var old = document.getElementById('load-again-old');
    if (!old || !tooOld) return;
    var lines = tooOld.querySelectorAll('h1, p');
    old.textContent = '';
    for (var i = 0; i < lines.length; i++) {
      var line = document.createElement('p');
      line.textContent = lines[i].textContent.replace(/\s+/g, ' ');
      old.appendChild(line);
    }
    old.hidden = false;
  }

  function start() {
    if (isStarted || isDrawn() || isTooOld()) return;
    isStarted = true;
    var count = tries();
    if (isSyntaxStart && count >= WAITS.length - 1) showWhyToo();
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
