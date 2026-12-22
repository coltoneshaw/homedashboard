import { renderHook, act } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { noteServerVersion, resetNewVersion, useReloadOnNewVersion } from './newVersion';

const reload = vi.fn();

beforeEach(() => {
  vi.useFakeTimers();
  vi.stubGlobal('location', { reload });
  sessionStorage.clear();
  resetNewVersion();
  reload.mockClear();
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  document.body.replaceChildren();
});

function open(versions: string[], before?: () => void) {
  renderHook(() => {
    useReloadOnNewVersion();
  });
  noteServerVersion('1');
  before?.();
  act(() => {
    for (const v of versions) noteServerVersion(v);
  });
}

const wait = (ms: number) => {
  act(() => {
    vi.advanceTimersByTime(ms);
  });
};

describe('reload on a new version', () => {
  it.each([
    { name: 'same version does not reload', versions: ['1'], calls: 1 - 1 },
    { name: 'a new version on an idle screen reloads once', versions: ['2'], calls: 1 },
    { name: 'the new version said again still reloads once', versions: ['2', '2'], calls: 1 },
  ])('$name', ({ versions, calls }) => {
    open(versions);
    wait(60_000);
    wait(60_000);
    expect(reload).toHaveBeenCalledTimes(calls);
  });

  it('waits while a dialog is open, then reloads', () => {
    const dialog = document.createElement('div');
    dialog.setAttribute('role', 'dialog');
    open(['2'], () => {
      document.body.append(dialog);
    });
    wait(90_000);
    expect(reload).not.toHaveBeenCalled();
    dialog.remove();
    wait(6000);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('waits while a text field has focus', () => {
    const input = document.createElement('input');
    open(['2'], () => {
      document.body.append(input);
      input.focus();
    });
    wait(90_000);
    expect(reload).not.toHaveBeenCalled();
    input.blur();
    wait(6000);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('waits while typing and while arranging', () => {
    const handle = document.createElement('div');
    handle.dataset['ownDrag'] = '';
    open(['2'], () => {
      document.body.append(handle);
    });
    wait(60_000);
    expect(reload).not.toHaveBeenCalled();
    handle.remove();
    document.dispatchEvent(new Event('keydown'));
    wait(20_000);
    expect(reload).not.toHaveBeenCalled();
    wait(20_000);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('does not loop when the versions still differ after a reload', () => {
    sessionStorage.setItem('homedashboard.reloadedFor', '2');
    open(['2']);
    wait(120_000);
    expect(reload).not.toHaveBeenCalled();
  });
});
