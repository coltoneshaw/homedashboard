import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { GoalChange, GoalNew } from '@/lib/wire';
import { Page, defineModule } from '@/shared/board';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import { goal, goalDetail, personList } from '@/test/wireFixtures';
import { eachSeries } from '@/test/goalSeries';
import { GoalSheetView } from '../GoalSheetView';
import { goalsModule } from '../module';

const user = userEvent.setup({ delay: null });

type Who = 'parent' | 'kid' | 'wall';

// Alex's PIN is 4821. The server says what GET /session says: a parent
// manages the goal, a kid and a bare wall do not.
function server(who: Who, state: 'active' | 'closed' = 'active', pausedOn?: string) {
  const sent: { pin: string | null; change?: GoalChange; made?: GoalNew }[] = [];
  const refusal = (pin: string | null) => {
    if (pin === null && who !== 'parent') {
      return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
    }
    return pin === null || pin === '4821' ? undefined : refuse(401, 'Wrong PIN. 3 tries left.');
  };
  const detail = goalDetail({
    ...goal({ id: 1, seriesId: 1, state, ...(pausedOn !== undefined && { pausedOn }) }),
    can: { ...goal().can, canManage: who === 'parent' },
  });
  return {
    sent,
    api: {
      ...goalsStubs(),
      'GET /people': () => personList(),
      ...eachSeries(() => detail),
      'PATCH /goals/{id}': ({ headers, body }: { headers: Headers; body: GoalChange }) => {
        const pin = headers.get('X-Parent-Pin');
        sent.push({ pin, change: body });
        return refusal(pin) ?? goalDetail();
      },
      'POST /goals': ({ headers, body }: { headers: Headers; body: GoalNew }) => {
        const pin = headers.get('X-Parent-Pin');
        sent.push({ pin, made: body });
        return refusal(pin) ?? goalDetail();
      },
    },
  };
}

// A page, so the screen around it asks for the PIN as the wall does.
function Sheet() {
  return (
    <Page title="Host">
      <GoalSheetView subject="1" onClose={vi.fn()} />
    </Page>
  );
}
const host = defineModule({
  id: 'sheethost',
  name: 'Host',
  routes: [{ path: '/host', Component: Sheet }],
});

function showSheet(who: Who) {
  const at = server(who);
  renderModule(host, { at: '/host', beside: [goalsModule], who, api: at.api });
  return at.sent;
}

async function tap(pad: HTMLElement, pin: string) {
  for (const digit of pin) await user.click(within(pad).getByRole('button', { name: digit }));
  await user.click(within(pad).getByRole('button', { name: 'OK' }));
}

async function editAndSave() {
  await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
  const form = await screen.findByRole('dialog', { name: 'Edit goal' });
  const title = within(form).getByRole('textbox', { name: /Goal/ });
  await user.clear(title);
  await user.type(title, 'Read thirteen books');
  await user.click(within(form).getByRole('button', { name: 'Save' }));
  return form;
}

describe("a goal's Edit, End and Delete", () => {
  it.each([
    { who: 'parent', edits: true, deletes: true },
    { who: 'wall', edits: true, deletes: false },
    { who: 'kid', edits: false, deletes: false },
  ] as const)(
    'for a $who: Edit and End $edits, Delete $deletes',
    async ({ who, edits, deletes }) => {
      showSheet(who);
      await screen.findByText('About this goal');
      if (edits) {
        expect(await screen.findByRole('button', { name: 'End goal' })).toBeVisible();
        expect(screen.getByRole('button', { name: 'Pause' })).toBeVisible();
        await user.click(screen.getByRole('button', { name: 'Edit this goal' }));
        const form = await screen.findByRole('dialog', { name: 'Edit goal' });
        expect(within(form).queryByRole('button', { name: 'Delete' }) !== null).toBe(deletes);
        return;
      }
      await new Promise((resolve) => {
        setTimeout(resolve, 200);
      });
      expect(screen.queryByRole('button', { name: 'Edit this goal' })).toBeNull();
      expect(screen.queryByRole('button', { name: 'End goal' })).toBeNull();
      expect(screen.queryByRole('button', { name: 'Pause' })).toBeNull();
    },
  );
});

describe("at a bare wall, the save asks for a parent's PIN", () => {
  it.each([
    { typed: ['4821'], pins: [null, '4821'] },
    { typed: ['1111', '4821'], pins: [null, '1111', '4821'] },
  ])('Edit: sends the change once more with it and closes: $typed', async ({ typed, pins }) => {
    const sent = showSheet('wall');
    await editAndSave();
    const pad = await screen.findByRole('dialog', { name: "A parent's PIN" });
    for (const pin of typed) {
      await tap(pad, pin);
      if (pin !== '4821') {
        expect(await within(pad).findByText('Wrong PIN. 3 tries left.')).toBeVisible();
      }
    }
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Edit goal' })).toBeNull();
    });
    expect(sent.map((each) => each.pin)).toEqual(pins);
    expect(sent.at(-1)?.change).toEqual({ title: 'Read thirteen books' });
  });

  it('Edit: a wrong PIN, then Cancel, saves nothing and keeps the title', async () => {
    const sent = showSheet('wall');
    const form = await editAndSave();
    const pad = await screen.findByRole('dialog', { name: "A parent's PIN" });
    await tap(pad, '1111');
    expect(await within(pad).findByText('Wrong PIN. 3 tries left.')).toBeVisible();
    const cross = pad.querySelector<HTMLButtonElement>('.mantine-Modal-close');
    if (!cross) throw new Error('the pad has no cross');
    await user.click(cross);
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: "A parent's PIN" })).toBeNull();
    });
    expect(within(form).getByRole('textbox', { name: /Goal/ })).toHaveValue('Read thirteen books');
    expect(sent.map((each) => each.pin)).toEqual([null, '1111']);
  });

  it('End: sends the close once more with it', async () => {
    const sent = showSheet('wall');
    await user.click(await screen.findByRole('button', { name: 'End goal' }));
    const dialog = await screen.findByRole('dialog', { name: /End/ });
    await user.selectOptions(within(dialog).getByLabelText('How did it end?'), 'dropped');
    await user.click(within(dialog).getByRole('button', { name: 'End goal' }));
    await tap(await screen.findByRole('dialog', { name: "A parent's PIN" }), '4821');
    await waitFor(() => {
      expect(sent.map((each) => each.pin)).toEqual([null, '4821']);
    });
    expect(sent.at(-1)?.change).toEqual({ state: 'closed', outcome: 'dropped' });
  });

  it('End: a wrong PIN, then the pad closed, ends nothing', async () => {
    const sent = showSheet('wall');
    await user.click(await screen.findByRole('button', { name: 'End goal' }));
    const dialog = await screen.findByRole('dialog', { name: /End/ });
    await user.selectOptions(within(dialog).getByLabelText('How did it end?'), 'dropped');
    await user.click(within(dialog).getByRole('button', { name: 'End goal' }));
    const pad = await screen.findByRole('dialog', { name: "A parent's PIN" });
    await tap(pad, '1111');
    expect(await within(pad).findByText('Wrong PIN. 3 tries left.')).toBeVisible();
    const cross = pad.querySelector<HTMLButtonElement>('.mantine-Modal-close');
    if (!cross) throw new Error('the pad has no cross');
    await user.click(cross);
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: "A parent's PIN" })).toBeNull();
    });
    expect(sent.map((each) => each.pin)).toEqual([null, '1111']);
  });

  it.each([
    { pausedOn: undefined, press: 'Pause', change: { state: 'paused' } },
    { pausedOn: '2026-12-27', press: 'Resume', change: { state: 'active' } },
  ])(
    '$press: sends the change once more with the PIN, and asks nothing else',
    async ({ pausedOn, press, change }) => {
      const at = server('wall', 'active', pausedOn);
      renderModule(host, { at: '/host', beside: [goalsModule], who: 'wall', api: at.api });
      await user.click(await screen.findByRole('button', { name: press }));
      await tap(await screen.findByRole('dialog', { name: "A parent's PIN" }), '4821');
      await waitFor(() => {
        expect(at.sent.map((each) => each.pin)).toEqual([null, '4821']);
      });
      expect(at.sent.at(-1)?.change).toEqual(change);
    },
  );

  it('Open again: sends the change once more with the PIN', async () => {
    const at = server('wall', 'closed');
    renderModule(host, { at: '/host', beside: [goalsModule], who: 'wall', api: at.api });
    await user.click(await screen.findByRole('button', { name: 'Open again' }));
    await tap(await screen.findByRole('dialog', { name: "A parent's PIN" }), '4821');
    await waitFor(() => {
      expect(at.sent.map((each) => each.pin)).toEqual([null, '4821']);
    });
    expect(at.sent.at(-1)?.change).toEqual({ state: 'active' });
  });

  it('Add goal: sends the goal once more with it', async () => {
    const at = server('wall');
    renderModule(goalsModule, { at: '/goals', who: 'wall', api: at.api });
    await user.click(await screen.findByRole('button', { name: 'Add goal' }));
    const form = await screen.findByRole('dialog', { name: 'Add goal' });
    await user.type(within(form).getByRole('textbox', { name: /Goal/ }), 'Swim');
    await user.type(within(form).getByRole('textbox', { name: /Target/ }), '5');
    await user.click(within(form).getByRole('button', { name: 'Add goal' }));
    await tap(await screen.findByRole('dialog', { name: "A parent's PIN" }), '4821');
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Add goal' })).toBeNull();
    });
    expect(at.sent.map((each) => each.pin)).toEqual([null, '4821']);
    expect(at.sent.at(-1)?.made).toMatchObject({ title: 'Swim' });
  });
});

async function fillAndAdd() {
  const form = await screen.findByRole('dialog', { name: 'Add goal' });
  await user.type(within(form).getByRole('textbox', { name: /Goal/ }), 'Swim');
  await user.type(within(form).getByRole('textbox', { name: /Target/ }), '5');
  await user.click(within(form).getByRole('button', { name: 'Add goal' }));
}

describe('Add goal, by reader', () => {
  it.each([
    { name: 'a parent', who: 'parent', pad: false, typed: undefined, pins: [null], closed: true },
    {
      name: 'a wall, PIN right',
      who: 'wall',
      pad: true,
      typed: '4821',
      pins: [null, '4821'],
      closed: true,
    },
    {
      name: 'a wall, PIN wrong',
      who: 'wall',
      pad: true,
      typed: '1111',
      pins: [null, '1111'],
      closed: false,
    },
    {
      name: 'a wall, pad closed',
      who: 'wall',
      pad: true,
      typed: undefined,
      pins: [null],
      closed: false,
    },
    {
      name: 'a kid',
      who: 'kid',
      pad: false,
      typed: undefined,
      pins: [],
      closed: false,
      button: false,
    },
  ] as const)('$name', async ({ who, pad, typed, pins, closed, ...rest }) => {
    const at = server(who);
    renderModule(goalsModule, { at: '/goals', who, api: at.api });
    if ('button' in rest) {
      await screen.findByRole('heading', { name: /Goals|goals/ });
      await new Promise((resolve) => {
        setTimeout(resolve, 200);
      });
      expect(screen.queryByRole('button', { name: 'Add goal' })).toBeNull();
      return;
    }
    await user.click(await screen.findByRole('button', { name: 'Add goal' }));
    await fillAndAdd();
    if (pad) {
      const keys = await screen.findByRole('dialog', { name: "A parent's PIN" });
      if (typed) {
        await tap(keys, typed);
        if (typed !== '4821') await within(keys).findByText('Wrong PIN. 3 tries left.');
      }
      if (!closed) {
        const cross = keys.querySelector<HTMLButtonElement>('.mantine-Modal-close');
        if (!cross) throw new Error('the pad has no cross');
        await user.click(cross);
      }
    }
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Add goal' }) === null).toBe(closed);
    });
    expect(at.sent.map((each) => each.pin)).toEqual(pins);
  });
});
