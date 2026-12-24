import { readFileSync } from 'node:fs';
import { runInThisContext } from 'node:vm';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// The page a browser too old for the wall falls back to: index.html's block and
// public/fallback.js, run in jsdom the way the browser runs them.
const page = readFileSync('index.html', 'utf8');
const source = readFileSync('public/fallback.js', 'utf8');

function blockMarkup(): string {
  const found = /<div id="too-old"[\s\S]*?<\/div>/.exec(page);
  if (!found) throw new Error('index.html has no too-old block');
  return found[0];
}

function openPage() {
  document.body.innerHTML = `<div id="root"></div>${blockMarkup()}`;
  return {
    block: document.querySelector<HTMLElement>('#too-old'),
    root: document.querySelector<HTMLElement>('#root'),
  };
}

// The script runs in the test's own window, the way a page runs it. A nomodule
// script is the one `document.currentScript` names.
function run(isNoModule = false) {
  const script = document.createElement('script');
  if (isNoModule) script.setAttribute('nomodule', '');
  Object.defineProperty(document, 'currentScript', { value: script, configurable: true });
  runInThisContext(source);
  Reflect.deleteProperty(document, 'currentScript');
}

function isShown(block: HTMLElement | null) {
  return block !== null && !block.hidden;
}

async function nextTick() {
  await Promise.resolve();
  await new Promise((resolve) => {
    setTimeout(resolve, 0);
  });
}

describe('the too-old page', () => {
  beforeEach(() => {
    // jsdom has no module scripts; a browser that runs the app does.
    Object.defineProperty(HTMLScriptElement.prototype, 'noModule', {
      value: false,
      configurable: true,
    });
  });

  afterEach(() => {
    vi.useRealTimers();
    document.body.replaceChildren();
    Reflect.deleteProperty(HTMLScriptElement.prototype, 'noModule');
  });

  it('says what is wrong and what works', () => {
    const { block } = openPage();
    expect(block?.querySelector('h1')?.textContent).toBe(
      'This browser is too old to show the wall.',
    );
    expect(block?.querySelector('p')?.textContent.replaceAll(/\s+/g, ' ').trim()).toBe(
      'Use Safari 14.1 (iPadOS 14.5) or Chrome 85 or newer. It looks best on Safari 16.4 and Chrome 111.',
    );
  });

  it('starts hidden, and stays hidden in a browser that runs the app', () => {
    const { block } = openPage();
    run();
    expect(isShown(block)).toBe(false);
  });

  it.each([
    { what: 'it has no ResizeObserver', lack: () => vi.stubGlobal('ResizeObserver', undefined) },
    { what: 'it has no fetch', lack: () => vi.stubGlobal('fetch', undefined) },
    {
      what: 'it has no module scripts',
      lack: () => Reflect.deleteProperty(HTMLScriptElement.prototype, 'noModule'),
    },
  ])('shows when $what', ({ lack }) => {
    const { block } = openPage();
    lack();
    run();
    expect(isShown(block)).toBe(true);
  });

  it('shows from the nomodule copy', () => {
    const { block } = openPage();
    run(true);
    expect(isShown(block)).toBe(true);
  });

  it('runs safely twice, as a browser without modules does: one watcher, shown once', () => {
    const { block, root } = openPage();
    const add = vi.spyOn(globalThis, 'addEventListener');
    run();
    const first = add.mock.calls.length;
    run(true);
    expect(add.mock.calls).toHaveLength(first);
    expect(isShown(block)).toBe(true);
    root?.append(document.createElement('main'));
    add.mockRestore();
  });

  it.each([
    {
      what: 'the app script does not parse',
      error: new SyntaxError('Unexpected token'),
      says: true,
    },
    { what: 'something else throws', error: new TypeError('x is not a function'), says: false },
  ])('when $what, shows: $says', ({ error, says }) => {
    const { block } = openPage();
    run();
    dispatchEvent(
      new ErrorEvent('error', {
        error,
        message: String(error),
        filename: `${location.origin}/assets/index-NEW.js`,
      }),
    );
    expect(isShown(block)).toBe(says);
    expect(block?.dataset['why']).toBe(says ? 'syntax' : undefined);
  });

  it.each([
    { what: 'another site', filename: 'https://elsewhere.test/assets/index-NEW.js' },
    { what: 'a script outside /assets/', filename: `${location.origin}/ground.js` },
    { what: 'nowhere said', filename: '' },
  ])('stays hidden for a SyntaxError from $what: only the app script counts', ({ filename }) => {
    const { block } = openPage();
    run();
    dispatchEvent(
      new ErrorEvent('error', { error: new SyntaxError('x'), message: 'SyntaxError', filename }),
    );
    expect(isShown(block)).toBe(false);
  });

  it('says why: a browser that lacks something stays lacking after a script error', () => {
    const { block } = openPage();
    vi.stubGlobal('ResizeObserver', undefined);
    run();
    expect(block?.dataset['why']).toBe('lacks');
    dispatchEvent(
      new ErrorEvent('error', {
        error: new SyntaxError('x'),
        message: 'SyntaxError',
        filename: `${location.origin}/assets/index-NEW.js`,
      }),
    );
    expect(block?.dataset['why']).toBe('lacks');
  });

  it.each([
    { what: 'the page is slow or the server is down', wait: 120_000 },
    { what: 'the page has loaded and drawn nothing yet', wait: 21_000 },
  ])('stays hidden when $what: an empty page is not a too-old browser', ({ wait }) => {
    vi.useFakeTimers();
    const { block } = openPage();
    run();
    dispatchEvent(new Event('load'));
    vi.advanceTimersByTime(wait);
    expect(isShown(block)).toBe(false);
  });

  it('does not show over an app that has drawn, even on a script error', () => {
    const { block, root } = openPage();
    run();
    root?.append(document.createElement('main'));
    dispatchEvent(
      new ErrorEvent('error', {
        error: new SyntaxError('late'),
        message: 'SyntaxError',
        filename: `${location.origin}/assets/index-NEW.js`,
      }),
    );
    expect(isShown(block)).toBe(false);
  });

  it('goes the moment the app draws', async () => {
    const { block, root } = openPage();
    vi.stubGlobal('ResizeObserver', undefined);
    run();
    expect(isShown(block)).toBe(true);
    root?.append(document.createElement('main'));
    await nextTick();
    expect(document.querySelector('#too-old')).toBeNull();
  });
});
