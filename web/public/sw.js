// Phone notices: the worker a phone wakes when the wall sends it a push.
//
// It has two handlers and nothing else. There is no fetch handler, so it
// caches nothing and never serves a page. A push carries only a delivery
// token, never words: the worker asks the wall for the line with the phone's
// own cookie and shows the one fixed sentence the wall answers. A phone must
// show something for every push or it loses them, so when it cannot ask, or
// the answer is not a line, it shows the neutral one. It never shows text from
// the push itself.
//
// A classic script in old syntax, like the others beside it: the server serves
// it as a file from the site's root, so its scope is the whole site.
'use strict';

var NEUTRAL = 'Something new on the wall.';
var DELIVERY = '/api/v1/push/deliveries';
// A delivery token: 16 random bytes, base64url without padding.
var TOKEN = /^[A-Za-z0-9_-]{22}$/;
// The longest line a module may declare.
var MOST = 40;

// The token in a push, or nothing. The push is a small JSON object padded
// with spaces; anything else is no token.
function tokenOf(data) {
  if (!data) return undefined;
  try {
    var sent = JSON.parse(data.text());
    if (sent && sent.v === 1 && typeof sent.d === 'string' && TOKEN.test(sent.d)) return sent.d;
  } catch (e) {
    return undefined;
  }
  return undefined;
}

// The wall's line for a token, or the neutral line when it cannot say.
function lineFor(token) {
  if (!token) return Promise.resolve(NEUTRAL);
  return fetch(DELIVERY, {
    method: 'POST',
    credentials: 'same-origin',
    cache: 'no-store',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ token: token }),
  })
    .then(function (answer) {
      if (!answer.ok) return NEUTRAL;
      return answer.json().then(function (body) {
        var line = body && body.line;
        return typeof line === 'string' && line.length > 0 && line.length <= MOST ? line : NEUTRAL;
      });
    })
    .catch(function () {
      return NEUTRAL;
    });
}

self.addEventListener('push', function (event) {
  var token = tokenOf(event.data);
  event.waitUntil(
    lineFor(token).then(function (line) {
      // The tag is the token, so a push delivered twice replaces itself.
      return self.registration.showNotification(line, { tag: token || 'wall' });
    }),
  );
});

// A tap opens the wall: the window already open on it, or a new one at the
// start. Never another address.
self.addEventListener('notificationclick', function (event) {
  event.notification.close();
  event.waitUntil(
    self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then(function (open) {
      for (var i = 0; i < open.length; i++) {
        if (new URL(open[i].url).origin === self.location.origin && 'focus' in open[i]) {
          return open[i].focus();
        }
      }
      return self.clients.openWindow('/');
    }),
  );
});
