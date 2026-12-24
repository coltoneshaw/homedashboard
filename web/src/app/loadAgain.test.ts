import { readFileSync } from 'node:fs';
import { runInThisContext } from 'node:vm';
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { WHOLE_ATTRIBUTE } from '@/lib/wholeMark';

// The net under the app: index.html's load-again words and public/loadAgain.js,
// run in jsdom the way the browser runs them, before the app's own script.
const page = readFileSync('index.html', 'utf8');
const source = readFileSync('public/loadAgain.js', 'utf8');
const fallback = readFileSync('public/fallback.js', 'utf8');
const TRIES = 'wall.loadAgainTries';
const SECOND = 1000;
const MINUTE = 60 * SECOND;

function markup(id: string): string {
  const found = new DOMParser().parseFromString(page, 'text/html').querySelector(`#${id}`);
  if (!found) throw new Error(`index.html has no ${id}`);
  return found.outerHTML;
}

const reload = vi.fn();
// Where the page is, kept before each test stands in its own location.
const here = { host: location.host, origin: location.origin };
const server: { health: 'ok' | 'down' | 'away' } = { health: 'ok' };
const fetched = vi.fn();

// What each run added to the window, taken off again after the test, so a run
// from an earlier test never hears this test's faults.
const added: [EventTarget, string, EventListenerOrEventListenerObject, boolean][] = [];

function openPage() {
  document.body.innerHTML = `<div id="root"></div>${markup('too-old')}${markup('load-again')}`;
  const original = addEventListener.bind(globalThis);
  const add = vi
    .spyOn(globalThis, 'addEventListener')
    .mockImplementation((type, listener, options) => {
      added.push([globalThis, type, listener, options === true]);
      original(type, listener, options);
    });
  const onDocument = document.addEventListener.bind(document);
  const addOnDocument = vi
    .spyOn(document, 'addEventListener')
    .mockImplementation((type, listener, options) => {
      added.push([document, type, listener, options === true]);
      onDocument(type, listener, options);
    });
  // fallback.js runs first, as index.html loads it, in a browser with modules.
  Object.defineProperty(HTMLScriptElement.prototype, 'noModule', {
    value: false,
    configurable: true,
  });
  runInThisContext(fallback);
  runInThisContext(source);
  Reflect.deleteProperty(HTMLScriptElement.prototype, 'noModule');
  add.mockRestore();
  addOnDocument.mockRestore();
}

// The app's script did not parse: cut short with a clean close, or a browser
// too old for its syntax. Both look the same to the page.
function syntaxError() {
  dispatchEvent(
    new ErrorEvent('error', {
      error: new SyntaxError('Unexpected end of input'),
      message: 'Uncaught SyntaxError: Unexpected end of input',
      filename: `${here.origin}/assets/index-NEW.js`,
    }),
  );
}

function isTooOldShown(): boolean {
  const block = document.querySelector<HTMLElement>('#too-old');
  return block !== null && !block.hidden;
}

function words(): string | null {
  const box = document.querySelector<HTMLElement>('#load-again');
  const line = document.querySelector<HTMLElement>('#load-again-words');
  return box && line && !box.hidden ? line.textContent.trim() : null;
}

// What a screen reader is told: the phase alone.
function said(): string | null {
  return document.querySelector('[role="status"]')?.textContent ?? null;
}

function failScript() {
  const script = document.createElement('script');
  script.type = 'module';
  document.body.append(script);
  script.dispatchEvent(new Event('error'));
}

// The app's script came down and ran; a whole one set the end mark as its
// last statement.
function loadScript(address: string, { isWhole = false, type = 'module' } = {}) {
  if (isWhole) document.documentElement.setAttribute(WHOLE_ATTRIBUTE, '');
  const script = document.createElement('script');
  script.type = type;
  script.setAttribute('src', address);
  document.body.append(script);
  script.dispatchEvent(new Event('load'));
}

function draw() {
  document.documentElement.dataset['drawn'] = '';
}

// Lets the health answer's promises settle under fake timers.
async function settle(ms = 0) {
  await vi.advanceTimersByTimeAsync(ms);
}

describe('loading the wall again when the app never draws', () => {
  // The shared setup's afterEach imports the board package; this file imports
  // nothing else, so on a cold, busy runner the first test's hook paid for it
  // and timed out. Loaded once here, with room.
  beforeAll(async () => {
    await import('@/shared/board');
  }, 60_000);

  beforeEach(() => {
    vi.useFakeTimers();
    server.health = 'ok';
    reload.mockClear();
    fetched.mockClear();
    vi.stubGlobal('location', { reload, host: here.host });
    vi.stubGlobal('fetch', (url: string) => {
      fetched(url);
      if (server.health === 'away') return new Promise(() => undefined);
      return Promise.resolve(
        server.health === 'ok'
          ? Response.json({ status: 'ok' })
          : new Response('Bad Gateway', { status: 502 }),
      );
    });
    sessionStorage.clear();
    localStorage.clear();
  });

  afterEach(() => {
    for (const [target, type, listener, capture] of added.splice(0)) {
      target.removeEventListener(type, listener, capture);
    }
    vi.useRealTimers();
    vi.unstubAllGlobals();
    document.body.replaceChildren();
    delete document.documentElement.dataset['drawn'];
    document.documentElement.removeAttribute(WHOLE_ATTRIBUTE);
    sessionStorage.clear();
  });

  it('says nothing and asks nothing while the app draws in time', async () => {
    openPage();
    await settle(5 * SECOND);
    draw();
    await settle(10 * MINUTE);
    expect(words()).toBeNull();
    expect(fetched).not.toHaveBeenCalled();
    expect(reload).not.toHaveBeenCalled();
  });

  it.each([
    { what: "the app's script fails to load", fault: failScript, after: 0 },
    { what: 'the app has not drawn after 30 seconds', fault: () => undefined, after: 30 * SECOND },
  ])('when $what, counts down from 10 and loads again', async ({ fault, after }) => {
    openPage();
    fault();
    await settle(after);
    expect(words()).toBe('Loading again in 10');
    await settle(3 * SECOND);
    expect(words()).toBe('Loading again in 7');
    expect(reload).not.toHaveBeenCalled();
    await settle(7 * SECOND);
    expect(fetched).toHaveBeenCalledWith('/api/v1/health');
    expect(reload).toHaveBeenCalledOnce();
    expect(sessionStorage.getItem(TRIES)).toBe('1');
  });

  it('does not start before 30 seconds when nothing failed', async () => {
    openPage();
    await settle(29 * SECOND);
    expect(words()).toBeNull();
  });

  it('ignores an error that is not the app script failing to load', async () => {
    openPage();
    dispatchEvent(new ErrorEvent('error', { error: new TypeError('x'), message: 'x' }));
    const image = document.createElement('img');
    document.body.append(image);
    image.dispatchEvent(new Event('error'));
    await settle(SECOND);
    expect(words()).toBeNull();
  });

  it.each([
    { tries: 0, wait: 10 },
    { tries: 1, wait: 30 },
    { tries: 2, wait: 120 },
    { tries: 3, wait: 300 },
    { tries: 4, wait: 300 },
    { tries: 40, wait: 300 },
  ])('after $tries reloads in a row, waits $wait seconds', async ({ tries, wait }) => {
    if (tries > 0) sessionStorage.setItem(TRIES, String(tries));
    openPage();
    failScript();
    expect(words()).toBe(`Loading again in ${String(wait)}`);
    await settle((wait - 1) * SECOND);
    expect(reload).not.toHaveBeenCalled();
    await settle(SECOND);
    expect(reload).toHaveBeenCalledOnce();
    expect(sessionStorage.getItem(TRIES)).toBe(String(tries + 1));
  });

  it.each([
    { what: 'answers an error', state: 'down' as const },
    { what: 'does not answer', state: 'away' as const },
  ])(
    'while the server $what, waits for it, asking every 10 seconds, and spends no try',
    async ({ state }) => {
      server.health = state;
      openPage();
      failScript();
      await settle(10 * SECOND);
      await settle(8 * SECOND);
      expect(words()).toBe('Waiting for the server');
      expect(reload).not.toHaveBeenCalled();
      expect(sessionStorage.getItem(TRIES)).toBeNull();
      const asked = fetched.mock.calls.length;
      await settle(10 * SECOND);
      expect(fetched.mock.calls.length).toBe(asked + 1);
      server.health = 'ok';
      await settle(18 * SECOND);
      expect(reload).toHaveBeenCalledOnce();
      expect(sessionStorage.getItem(TRIES)).toBe('1');
    },
  );

  it('goes, and forgets the count, the moment the app draws', async () => {
    sessionStorage.setItem(TRIES, '2');
    openPage();
    await settle(30 * SECOND);
    expect(words()).toBe('Loading again in 120');
    draw();
    await settle(0);
    expect(words()).toBeNull();
    expect(sessionStorage.getItem(TRIES)).toBeNull();
    await settle(10 * MINUTE);
    expect(reload).not.toHaveBeenCalled();
  });

  it('stays out of the way of the too-old block', async () => {
    openPage();
    const tooOld = document.querySelector<HTMLElement>('#too-old');
    if (tooOld) tooOld.hidden = false;
    failScript();
    await settle(10 * MINUTE);
    expect(words()).toBeNull();
    expect(reload).not.toHaveBeenCalled();
  });

  it('tells a screen reader each phase once, not each second of the count', async () => {
    const told: string[] = [];
    openPage();
    const status = document.querySelector('[role="status"]');
    if (!status) throw new Error('no status');
    new MutationObserver(() => {
      told.push(status.textContent);
    }).observe(status, { childList: true, characterData: true, subtree: true });
    server.health = 'down';
    failScript();
    await settle(10 * SECOND);
    await settle(8 * SECOND);
    await settle(30 * SECOND);
    expect(said()).toBe('Waiting for the server');
    expect(told).toEqual(['Loading again', 'Waiting for the server']);
    expect(document.querySelector('#load-again-words')?.getAttribute('aria-hidden')).toBe('true');
  });

  it('waits the longest in a tab that reads but will not keep', () => {
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('full');
    });
    openPage();
    failScript();
    expect(words()).toBe('Loading again in 300');
    vi.restoreAllMocks();
  });

  it.each([
    { drew: true, tries: 0, wait: 10 },
    { drew: true, tries: 1, wait: 30 },
    { drew: true, tries: 5, wait: 300 },
    { drew: false, tries: 0, wait: 10 },
  ])(
    'a script that does not parse, in a browser that drew before: $drew, after $tries reloads, loads again in $wait',
    async ({ drew, tries, wait }) => {
      if (drew) localStorage.setItem('wall.drew', '1');
      if (tries > 0) sessionStorage.setItem(TRIES, String(tries));
      openPage();
      syntaxError();
      expect(isTooOldShown()).toBe(false);
      expect(words()).toBe(`Loading again in ${String(wait)}`);
      await settle(wait * SECOND);
      expect(reload).toHaveBeenCalledOnce();
    },
  );

  it('keeps the too-old block hidden when the script fails to parse again while the words are up', () => {
    localStorage.setItem('wall.drew', '1');
    openPage();
    syntaxError();
    syntaxError();
    expect(isTooOldShown()).toBe(false);
    expect(words()).toBe('Loading again in 10');
  });

  it.each([
    {
      what: 'a script that does not parse, at the longest wait',
      fault: syntaxError,
      tries: 3,
      shows: true,
    },
    {
      what: 'a script that does not parse, before the longest wait',
      fault: syntaxError,
      tries: 2,
      shows: false,
    },
    {
      what: 'a script that fails to load, at the longest wait',
      fault: failScript,
      tries: 3,
      shows: false,
    },
  ])(
    'on a browser that drew before, $what, says the browser may be the cause: $shows',
    ({ fault, tries, shows }) => {
      localStorage.setItem('wall.drew', '1');
      sessionStorage.setItem(TRIES, String(tries));
      openPage();
      fault();
      const old = document.querySelector<HTMLElement>('#load-again-old');
      expect(old !== null && !old.hidden).toBe(shows);
      if (shows) {
        expect(old?.textContent.replaceAll(/\s+/g, ' ').trim()).toBe(
          'Still not loading. If this browser is old, it may be the cause: use Safari 14.1 (iPadOS 14.5) or Chrome 85 or newer.',
        );
        expect(old?.textContent).not.toContain('too old to show the wall');
      }
      expect(isTooOldShown()).toBe(false);
    },
  );

  it('a script that does not parse again after a reload, in a browser that never drew, is too old', async () => {
    sessionStorage.setItem(TRIES, '1');
    openPage();
    syntaxError();
    await settle(10 * MINUTE);
    expect(isTooOldShown()).toBe(true);
    expect(words()).toBeNull();
    expect(reload).not.toHaveBeenCalled();
  });

  it('a browser that lacks something is too old, even one that drew before', async () => {
    localStorage.setItem('wall.drew', '1');
    vi.stubGlobal('ResizeObserver', undefined);
    openPage();
    syntaxError();
    await settle(10 * MINUTE);
    expect(isTooOldShown()).toBe(true);
    expect(document.querySelector<HTMLElement>('#too-old')?.dataset['why']).toBe('lacks');
    expect(reload).not.toHaveBeenCalled();
  });

  it('counts a browser whose storage throws as one that never drew', async () => {
    sessionStorage.setItem(TRIES, '1');
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation((key) => {
      if (key === 'wall.drew') throw new Error('refused');
      return key === TRIES ? '1' : null;
    });
    openPage();
    syntaxError();
    await settle(10 * MINUTE);
    expect(isTooOldShown()).toBe(true);
    expect(reload).not.toHaveBeenCalled();
    vi.restoreAllMocks();
  });

  it('waits the longest in a tab that keeps nothing', () => {
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('refused');
    });
    openPage();
    failScript();
    expect(words()).toBe('Loading again in 300');
    vi.restoreAllMocks();
  });

  it('names the end mark the build sets', () => {
    expect(source).toContain(`'${WHOLE_ATTRIBUTE}'`);
  });

  it.each([
    { what: 'the built script with no end mark', address: '/assets/index-NEW.js', at: 'once' },
    {
      what: 'a whole built script',
      address: '/assets/index-NEW.js',
      isWhole: true,
      at: 'the drawn wait',
    },
    {
      what: "the dev server's script, which has no mark",
      address: '/src/app/main.tsx',
      at: 'the drawn wait',
    },
    {
      what: 'a script from another site',
      address: 'https://elsewhere.test/assets/index-NEW.js',
      at: 'the drawn wait',
    },
    {
      what: 'a classic script under /assets/',
      address: '/assets/other.js',
      type: 'text/javascript',
      at: 'the drawn wait',
    },
  ])(
    'after $what loads, starts at $at',
    async ({ address, isWhole = false, type = 'module', at }) => {
      openPage();
      loadScript(address, { isWhole, type });
      await settle();
      if (at === 'once') {
        expect(words()).toBe('Loading again in 10');
        return;
      }
      expect(words()).toBeNull();
      await settle(30 * SECOND);
      expect(words()).toBe('Loading again in 10');
    },
  );

  it('starts nothing for a script with no mark when the app has drawn', async () => {
    openPage();
    draw();
    loadScript('/assets/index-NEW.js');
    await settle(10 * MINUTE);
    expect(words()).toBeNull();
    expect(reload).not.toHaveBeenCalled();
  });

  it('keeps the same waits and the health ask before each reload for a script with no mark', async () => {
    sessionStorage.setItem(TRIES, '2');
    server.health = 'down';
    openPage();
    loadScript('/assets/index-NEW.js');
    await settle();
    expect(words()).toBe('Loading again in 120');
    await settle(120 * SECOND);
    expect(fetched).toHaveBeenCalledWith('/api/v1/health');
    expect(words()).toBe('Waiting for the server');
    expect(reload).not.toHaveBeenCalled();
    server.health = 'ok';
    await settle(10 * SECOND);
    expect(reload).toHaveBeenCalledTimes(1);
    expect(sessionStorage.getItem(TRIES)).toBe('3');
  });

  it('after the longest wait, keeps waiting five minutes each time for a script with no mark', async () => {
    sessionStorage.setItem(TRIES, '9');
    openPage();
    loadScript('/assets/index-NEW.js');
    await settle();
    expect(words()).toBe('Loading again in 300');
  });

  // A script that does not parse still loads: the error comes first, then the load.
  it('leaves the too-old block up when a browser that never drew cannot parse the script again', async () => {
    sessionStorage.setItem(TRIES, '1');
    openPage();
    syntaxError();
    loadScript('/assets/index-NEW.js');
    await settle(10 * MINUTE);
    expect(isTooOldShown()).toBe(true);
    expect(words()).toBeNull();
    expect(reload).not.toHaveBeenCalled();
  });
});
