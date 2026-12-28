import { act, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Session } from '@/lib/wire';
import { Figure, PageBar } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { moduleList, session, themes } from '@/test/wireFixtures';
import { resetNumbersHidden } from './useNumbersHidden';
import { Screen } from './Screen';

const nobody = session({ kind: 'device', canAdmin: false });
const alex = session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });

/**
A wall with two figures on it, answering who is here with whatever `who`
says at the time, and keeping every request it is asked in `asked`.
*/
function wall(who: { now: Session }) {
  stubApi({
    'GET /modules': () => moduleList(),
    'GET /notices': () => ({ notices: [] }),
    'GET /session': () => who.now,
    'GET /themes': () => themes({ active: 'everyday', shown: '', themes: [] }),
    'DELETE /session/pin': () => {
      who.now = nobody;
      return undefined;
    },
    'POST /session/pin': ({ body }) => {
      expect(body.pin).toBe('1234');
      who.now = alex;
      return alex;
    },
  });
  const asked: string[] = [];
  const answer = fetch;
  vi.stubGlobal('fetch', (input: RequestInfo | URL, init?: RequestInit) => {
    asked.push(`${init?.method ?? 'GET'} ${input instanceof Request ? input.url : String(input)}`);
    return answer(input, init);
  });
  return asked;
}

/**
The wall, with two figures on it.
*/
function draw() {
  return renderUi(
    <Screen active="/today" header={<PageBar title="Today" />}>
      <p>
        Saved <Figure value="1,250" />
      </p>
      <p>
        Done <Figure>42%</Figure>
      </p>
    </Screen>,
    { route: '/today' },
  );
}

function expectShown() {
  expect(screen.getByText('1,250')).toBeVisible();
  expect(screen.getByText('42%')).toBeVisible();
  expect(screen.queryByRole('img', { name: 'Hidden' })).not.toBeInTheDocument();
}

function expectHidden() {
  expect(screen.getAllByRole('img', { name: 'Hidden' })).toHaveLength(2);
  expect(screen.queryByText('1,250')).not.toBeInTheDocument();
  expect(screen.queryByText('42%')).not.toBeInTheDocument();
}

const HELD = 'Numbers are kept hidden: press and hold to show them';

// Holds a press on the eye for as long as it is asked, on fake timers.
async function press(user: ReturnType<typeof userEvent.setup>, eye: HTMLElement, ms: number) {
  await user.pointer({ keys: '[MouseLeft>]', target: eye });
  act(() => {
    vi.advanceTimersByTime(ms);
  });
  await user.pointer({ keys: '[/MouseLeft]', target: eye });
}

beforeEach(() => {
  localStorage.clear();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('the hide-numbers eye', () => {
  it('hides every figure on a tap and asks the server for nothing', async () => {
    const asked = wall({ now: nobody });
    draw();
    // Who is here has been answered, so nothing is still on its way.
    await screen.findByRole('button', { name: "A parent's PIN" });
    expectShown();
    const before = asked.length;
    await userEvent.click(screen.getByRole('button', { name: 'Hide the numbers' }));
    expectHidden();
    expect(screen.getByRole('button', { name: 'Show the numbers' })).toBeVisible();
    expect(asked.slice(before)).toEqual([]);
  });

  it('shows them again on a second tap', async () => {
    wall({ now: nobody });
    draw();
    await userEvent.click(await screen.findByRole('button', { name: 'Hide the numbers' }));
    expectHidden();
    await userEvent.click(screen.getByRole('button', { name: 'Show the numbers' }));
    expectShown();
  });

  it('shows them again when the person signs out', async () => {
    wall({ now: alex });
    draw();
    const leave = await screen.findByRole('button', { name: 'A parent is signed in. Sign out' });
    await userEvent.click(screen.getByRole('button', { name: 'Hide the numbers' }));
    expectHidden();
    await userEvent.click(leave);
    expect(await screen.findByRole('button', { name: "A parent's PIN" })).toBeVisible();
    expectShown();
  });

  it('stays hidden after sign-out when held', async () => {
    // Fake timers, so the long press is exactly as long as it needs to be.
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    wall({ now: alex });
    draw();
    const leave = await screen.findByRole('button', { name: 'A parent is signed in. Sign out' });
    await press(user, screen.getByRole('button', { name: 'Hide the numbers' }), 600);
    expect(screen.getByRole('button', { name: HELD })).toBeVisible();
    expectHidden();
    await user.click(leave);
    expect(await screen.findByRole('button', { name: "A parent's PIN" })).toBeVisible();
    expectHidden();
    // A tap while held does not show them.
    await user.click(screen.getByRole('button', { name: HELD }));
    expectHidden();
  });

  it('stays hidden after a remount when held', async () => {
    // Fake timers, so the long press is exactly as long as it needs to be.
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    wall({ now: nobody });
    const first = draw();
    await press(user, await screen.findByRole('button', { name: 'Hide the numbers' }), 600);
    expectHidden();
    first.unmount();
    // As a reload: what was only in memory is gone.
    resetNumbersHidden();
    draw();
    expect(await screen.findByRole('button', { name: HELD })).toBeVisible();
    expectHidden();
  });

  it('does not hold on an ordinary tap', async () => {
    // Fake timers, so the press is held just short of a long one.
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    wall({ now: nobody });
    const first = draw();
    await press(user, await screen.findByRole('button', { name: 'Hide the numbers' }), 500);
    // An ordinary tap: hidden, and nothing kept.
    expectHidden();
    expect(screen.getByRole('button', { name: 'Show the numbers' })).toBeVisible();
    expect(localStorage.getItem('numbersHidden')).toBeNull();
    first.unmount();
    resetNumbersHidden();
    draw();
    await screen.findByRole('button', { name: 'Hide the numbers' });
    expectShown();
  });

  it("releases a hold on a long press with a parent's PIN", async () => {
    // Fake timers, so the long press is exactly as long as it needs to be.
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    wall({ now: nobody });
    const first = draw();
    await screen.findByRole('button', { name: "A parent's PIN" });
    await press(user, screen.getByRole('button', { name: 'Hide the numbers' }), 600);
    expectHidden();
    await press(user, screen.getByRole('button', { name: HELD }), 600);
    const gate = await screen.findByRole('dialog', {
      name: "A parent's PIN",
    });
    expectHidden();
    for (const digit of '1234') {
      await user.click(within(gate).getByRole('button', { name: digit }));
    }
    await user.click(within(gate).getByRole('button', { name: 'OK' }));
    expect(await screen.findByRole('button', { name: 'Hide the numbers' })).toBeVisible();
    expectShown();
    first.unmount();
    resetNumbersHidden();
    draw();
    await screen.findByRole('button', { name: 'Hide the numbers' });
    expectShown();
  });

  it('holds and releases from the keyboard', async () => {
    wall({ now: alex });
    draw();
    await screen.findByRole('button', { name: 'A parent is signed in. Sign out' });
    screen.getByRole('button', { name: 'Hide the numbers' }).focus();
    await userEvent.keyboard('{Shift>}{Enter}{/Shift}');
    expect(screen.getByRole('button', { name: HELD })).toHaveFocus();
    expectHidden();
    // A parent is already here, so letting go asks for no PIN.
    await userEvent.keyboard('{Shift>}[Space]{/Shift}');
    expect(screen.getByRole('button', { name: 'Hide the numbers' })).toHaveFocus();
    expectShown();
  });
});
