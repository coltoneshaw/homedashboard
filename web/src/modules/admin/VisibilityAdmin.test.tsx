import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Uses, VisibilityRule, VisibleThing } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { personList } from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';

type Seed = Omit<VisibleThing, 'effective' | 'rule' | 'inheritedFrom'>;

const seeds: Seed[] = [
  { id: 'calendar.feeds', name: 'Calendars', module: 'calendar', isOpen: true },
  {
    id: 'calendar.feed.1',
    name: 'Family',
    module: 'calendar',
    parent: 'calendar.feeds',
    isOpen: true,
  },
  {
    id: 'calendar.feed.2',
    name: 'Work',
    module: 'calendar',
    parent: 'calendar.feeds',
    isOpen: true,
  },
  { id: 'money.budget', name: 'Budget', module: 'money', isOpen: false },
  { id: 'money.group.kids', name: 'Kids', module: 'money', parent: 'money.budget', isOpen: false },
  {
    id: 'money.category.swim',
    name: 'Swimming',
    module: 'money',
    parent: 'money.group.kids',
    isOpen: false,
  },
  {
    id: 'money.category.camp',
    name: 'Camp',
    module: 'money',
    parent: 'money.group.kids',
    isOpen: false,
  },
  // Open, in a closed parent: the server's nearest-rule answer is the thing's own.
  {
    id: 'money.mine',
    name: "A child's own Money",
    module: 'money',
    parent: 'money.budget',
    isOpen: true,
  },
];

/**
A server that works out who sees what the way the real one does: the nearest
rule on the thing and what it is in, and with none, the thing's own isOpen.
*/
function visibilityServer(
  options: {
    refusePut?: string;
    refuseWith?: { status: number; sentence: string };
    locked?: string[];
    // A refused PUT that leaves this thing locked, as when a rule was made behind the screen's back.
    lockOnRefusal?: string;
    // Rules already kept besides the locked ones.
    rulesToo?: VisibilityRule[];
    // What the server says uses each thing; nothing when unnamed.
    uses?: Record<string, Uses>;
  } = {},
) {
  let rules: VisibilityRule[] = [
    ...(options.locked ?? []).map((thing) => ({
      thing,
      audience: 'parents' as const,
      personIds: [],
      isLocked: true,
    })),
    ...(options.rulesToo ?? []),
  ];
  const puts: string[] = [];
  const asked: string[] = [];
  const deletes: string[] = [];
  const decide = (
    seed: Seed,
  ): { by?: string; audience: VisibilityRule['audience']; personIds: number[] } => {
    // A locked rule above decides, whatever a nearer rule says, as kit.Resolve does.
    let up: Seed | undefined = seed;
    while (up) {
      const id = up.id;
      const parent: string | undefined = up.parent;
      const lock = rules.find((each) => each.thing === id && each.isLocked);
      if (lock) return { by: id, audience: lock.audience, personIds: lock.personIds };
      up = seeds.find((each) => each.id === parent);
    }
    let at: Seed | undefined = seed;
    while (at) {
      const id = at.id;
      const rule = rules.find((each) => each.thing === id);
      if (rule) return { by: id, audience: rule.audience, personIds: rule.personIds };
      const parent: string | undefined = at.parent;
      at = seeds.find((each) => each.id === parent);
    }
    return { audience: seed.isOpen ? 'everyone' : 'parents', personIds: [] };
  };
  const things = (): VisibleThing[] =>
    seeds.map((seed) => {
      const { by, ...effective } = decide(seed);
      const rule = rules.find((each) => each.thing === seed.id);
      return {
        ...seed,
        effective,
        ...(rule && { rule }),
        ...(by && by !== seed.id && { inheritedFrom: by }),
      };
    });
  stubApi({
    'GET /people': () => personList(),
    'GET /visibility': () => ({ things: things(), rules }),
    'GET /visibility/{thing}/uses': ({ path }) => {
      const thing = path['thing'] ?? '';
      asked.push(thing);
      return options.uses?.[thing] ?? { goals: [], hiddenGoals: 0, tiles: 0 };
    },
    'PUT /visibility/{thing}': ({ path, body }) => {
      const thing = path['thing'] ?? '';
      puts.push(thing);
      if (options.refusePut === thing) {
        const { status, sentence } = options.refuseWith ?? {
          status: 403,
          sentence: 'Only a parent can do that.',
        };
        if (options.lockOnRefusal === thing)
          rules = [{ thing, audience: 'parents', personIds: [], isLocked: true }];
        return refuse(status, sentence);
      }
      rules = [
        ...rules.filter((rule) => rule.thing !== thing),
        { thing, audience: body.audience, personIds: body.personIds ?? [], isLocked: false },
      ];
      return { things: things(), rules };
    },
    'DELETE /visibility/{thing}': ({ path }) => {
      deletes.push(path['thing'] ?? '');
      rules = rules.filter((rule) => rule.thing !== path['thing']);
      return new Response(null, { status: 204 });
    },
  });
  return { rules: () => rules, puts, deletes, asked };
}

const line = (name: string) => within(screen.getByRole('treeitem', { name }));
const click = (name: string) => userEvent.click(screen.getByRole('button', { name }));
const show = () => renderUi(<AdminPage />, { route: '/visibility', surface: 'admin' });

async function openEditor(open: readonly string[], name: string) {
  for (const each of open)
    await userEvent.click(await screen.findByRole('button', { name: `Open ${each}` }));
  await userEvent.click(await screen.findByRole('button', { name: `Change who sees ${name}` }));
  return screen.findByRole('dialog', { name: `Who else sees ${name}` });
}

describe('VisibilityAdmin', () => {
  it('draws what the server says each thing has, and where it comes from', async () => {
    visibilityServer();
    show();
    await screen.findByRole('treeitem', { name: 'Calendars' });
    expect(line('Calendars').getByLabelText('Everyone')).toBeVisible();
    expect(line('Budget').getByLabelText('Only parents')).toBeVisible();
    await click('Open Calendars');
    expect(line('Family').getByLabelText('Everyone')).toBeVisible();
    await click('Open Budget');
    // An open child under a closed parent is what the server says, not what the parent is.
    expect(line("A child's own Money").getByLabelText('Everyone')).toBeVisible();
    expect(screen.getByText(/Parents see everything/)).toBeVisible();
  });

  it.each([
    ['a closed thing under a closed parent', ['Budget'], 'Kids', 'Only parents'],
    ['an open thing under an open parent', ['Calendars'], 'Family', 'Everyone'],
  ])('sends a pick that equals what it has: %s', async (_name, open, name, mark) => {
    const server = visibilityServer();
    show();
    const dialog = await openEditor(open, name);
    expect(line(name).getByLabelText(mark)).toBeVisible();
    if (mark === 'Everyone')
      await userEvent.click(within(dialog).getByRole('switch', { name: /Everyone/ }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.puts).toEqual([name === 'Kids' ? 'money.group.kids' : 'calendar.feed.1']);
    });
    expect(server.deletes).toEqual([]);
  });

  it('pins an open child under a closed parent to parents only', async () => {
    const server = visibilityServer();
    show();
    const dialog = await openEditor(['Budget'], "A child's own Money");
    await userEvent.click(within(dialog).getByRole('switch', { name: /Everyone/ }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.rules()).toEqual([
        { thing: 'money.mine', audience: 'parents', personIds: [], isLocked: false },
      ]);
    });
    expect(await line("A child's own Money").findByLabelText('Only parents')).toBeVisible();
  });

  it.each([
    { button: 'Cancel', puts: [] },
    { button: 'Save', puts: ['money.mine'] },
  ])(
    'asks first when goals and tiles use what is hidden, then $button',
    async ({ button, puts }) => {
      const server = visibilityServer({
        uses: {
          'money.mine': { goals: [{ id: 4, title: 'Save for a bike' }], hiddenGoals: 0, tiles: 1 },
        },
      });
      show();
      const editor = await openEditor(['Budget'], "A child's own Money");
      await userEvent.click(within(editor).getByRole('switch', { name: /Everyone/ }));
      await userEvent.click(within(editor).getByRole('button', { name: 'Save' }));
      const dialog = await screen.findByRole('dialog', { name: "Hide A child's own Money?" });
      expect(dialog).toHaveTextContent('1 goal and 1 tile use this');
      expect(dialog).toHaveTextContent('Save for a bike');
      expect(dialog).toHaveTextContent(
        'These goals still use it and still show to whoever they are shared with.',
      );
      expect(server.asked).toEqual(['money.mine']);
      await userEvent.click(within(dialog).getByRole('button', { name: button }));
      await waitFor(() => {
        expect(screen.queryByRole('dialog', { name: /Hide/ })).not.toBeInTheDocument();
      });
      expect(server.puts).toEqual(puts);
    },
  );

  it('shows a thing to everyone without asking', async () => {
    const server = visibilityServer({
      uses: { 'money.mine': { goals: [], hiddenGoals: 0, tiles: 3 } },
    });
    show();
    const dialog = await openEditor(['Budget'], "A child's own Money");
    await userEvent.click(within(dialog).getByRole('switch', { name: /Everyone/ }));
    await userEvent.click(within(dialog).getByRole('switch', { name: /Everyone/ }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.puts).toEqual(['money.mine']);
    });
    expect(server.asked).toEqual([]);
  });

  it('says where a line gets its audience, and clears its own rule', async () => {
    const server = visibilityServer();
    show();
    // Kids is given to a child; Swimming under it follows.
    const first = await openEditor(['Budget'], 'Kids');
    await userEvent.click(await within(first).findByRole('button', { name: 'Fi' }));
    await userEvent.click(within(first).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(server.rules()).toEqual([
      { thing: 'money.group.kids', audience: 'people', personIds: [3], isLocked: false },
    ]);
    await click('Open Kids');
    expect(line('Swimming').getByText('From Kids')).toBeVisible();

    // A line with no rule of its own has nothing to clear.
    const swim = await openEditor([], 'Swimming');
    expect(within(swim).queryByRole('button', { name: "Use the page's setting" })).toBeNull();
    await userEvent.click(within(swim).getByRole('button', { name: 'Cancel' }));

    const kids = await openEditor([], 'Kids');
    await userEvent.click(within(kids).getByRole('button', { name: "Use the page's setting" }));
    await waitFor(() => {
      expect(server.deletes).toEqual(['money.group.kids']);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(server.rules()).toEqual([]);
    expect(line('Swimming').queryByText('From Kids')).toBeNull();
  });

  it("shows the server's sentence on a refusal and keeps the choice", async () => {
    const server = visibilityServer({ refusePut: 'calendar.feed.2' });
    show();
    const dialog = await openEditor(['Calendars'], 'Work');
    await userEvent.click(within(dialog).getByRole('switch', { name: /Everyone/ }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('Only a parent can do that.')).toBeVisible();
    expect(screen.getByRole('dialog', { name: 'Who else sees Work' })).toBeVisible();
    expect(within(dialog).getByRole('switch', { name: /Everyone/ })).not.toBeChecked();
    expect(server.rules()).toEqual([]);
    // The list still says what is true, not the unsaved choice.
    expect(line('Work').getByLabelText('Everyone')).toBeVisible();
    // Cancel forgets the sentence: another line's editor does not show it.
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
    expect(line('Work').getByLabelText('Everyone')).toBeVisible();
    expect(line('Work').queryByLabelText('Only parents')).toBeNull();
    const other = await openEditor([], 'Family');
    expect(within(other).queryByText('Only a parent can do that.')).toBeNull();
  });

  it('keeps Save off until every write of several picked has answered', async () => {
    const server = visibilityServer({ refusePut: 'money.category.swim' });
    show();
    await userEvent.click(await screen.findByRole('button', { name: 'Open Budget' }));
    await click('Open Kids');
    await click('Pick several');
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pick Swimming' }));
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pick Camp' }));
    await click('Edit the 2 picked');
    const dialog = await screen.findByRole('dialog', { name: 'Who else sees the 2 picked' });
    await userEvent.click(await within(dialog).findByRole('button', { name: 'Fi' }));
    const save = within(dialog).getByRole('button', { name: 'Save' });
    // Two taps with no wait between them, as a double tap is.
    fireEvent.click(save);
    fireEvent.click(save);
    expect(await within(dialog).findByText('Only a parent can do that.')).toBeVisible();
    // Both were tried once, the one refused did not stop the other, and the dialog stays.
    expect(server.puts.toSorted((a, b) => a.localeCompare(b))).toEqual([
      'money.category.camp',
      'money.category.swim',
    ]);
    expect(within(dialog).getByRole('button', { name: 'Save' })).toBeEnabled();
  });

  it('cannot send twice on a double tap', async () => {
    const server = visibilityServer();
    show();
    const dialog = await openEditor(['Calendars'], 'Work');
    await userEvent.click(within(dialog).getByRole('switch', { name: /Everyone/ }));
    const save = within(dialog).getByRole('button', { name: 'Save' });
    await userEvent.dblClick(save);
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(server.puts).toEqual(['calendar.feed.2']);
  });

  it('gives several picked lines to a child in one go', async () => {
    const server = visibilityServer();
    show();
    await userEvent.click(await screen.findByRole('button', { name: 'Open Budget' }));
    await click('Open Kids');
    await click('Pick several');
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pick Swimming' }));
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pick Camp' }));
    await click('Edit the 2 picked');
    const dialog = await screen.findByRole('dialog', { name: 'Who else sees the 2 picked' });
    await userEvent.click(await within(dialog).findByRole('button', { name: 'Fi' }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Wren' }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.puts.toSorted((a, b) => a.localeCompare(b))).toEqual([
        'money.category.camp',
        'money.category.swim',
      ]);
    });
    // Each rule names both children.
    expect(server.rules().map((rule) => [rule.audience, rule.personIds.length])).toEqual([
      ['people', 2],
      ['people', 2],
    ]);
    expect(server.rules().every((rule) => rule.personIds.includes(3))).toBe(true);
    expect(screen.queryByRole('checkbox')).toBeNull();
  });

  it('draws a locked rule as locked, with no control to change it, and what is under it as locked by it', async () => {
    visibilityServer({ locked: ['money.group.kids'] });
    show();
    await userEvent.click(await screen.findByRole('button', { name: 'Open Budget' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Open Kids' }));
    expect(line('Kids').getByText('Locked to parents')).toBeVisible();
    expect(line('Kids').queryByRole('button', { name: 'Change who sees Kids' })).toBeNull();
    expect(line('Swimming').getByText('Locked by Kids')).toBeVisible();
    expect(line('Swimming').queryByRole('button', { name: 'Change who sees Swimming' })).toBeNull();
    // What is beside the lock is still the parent's to change.
    expect(
      line("A child's own Money").getByRole('button', {
        name: "Change who sees A child's own Money",
      }),
    ).toBeVisible();
  });

  it('offers a locked line no tick when several are picked', async () => {
    visibilityServer({ locked: ['money.group.kids'] });
    show();
    await userEvent.click(await screen.findByRole('button', { name: 'Open Budget' }));
    await userEvent.click(screen.getByRole('button', { name: 'Open Kids' }));
    await click('Pick several');
    expect(line('Kids').queryByRole('checkbox')).toBeNull();
    expect(line('Swimming').queryByRole('checkbox')).toBeNull();
    expect(line('Budget').getByRole('checkbox', { name: 'Pick Budget' })).toBeVisible();
  });

  it.each([
    ['PUT', 'The lock cannot be opened.'],
    ['DELETE', 'The lock cannot be removed.'],
  ])("shows the server's 409 sentence when a %s is refused", async (verb, sentence) => {
    const server = visibilityServer({
      refusePut: 'calendar.feed.2',
      refuseWith: { status: 409, sentence },
    });
    if (verb === 'DELETE') {
      stubApi({
        'GET /people': () => personList(),
        'GET /visibility': () => ({
          things: [
            {
              id: 'calendar.feed.2',
              name: 'Work',
              module: 'calendar',
              isOpen: true,
              effective: { audience: 'parents', personIds: [] },
              rule: {
                thing: 'calendar.feed.2',
                audience: 'parents',
                personIds: [],
                isLocked: false,
              },
            },
          ],
          rules: [],
        }),
        'DELETE /visibility/{thing}': () => refuse(409, sentence),
      });
    }
    show();
    const dialog = await openEditor(verb === 'PUT' ? ['Calendars'] : [], 'Work');
    if (verb === 'PUT') {
      await userEvent.click(within(dialog).getByRole('switch', { name: /Everyone/ }));
      await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    } else {
      await userEvent.click(within(dialog).getByRole('button', { name: "Use the page's setting" }));
    }
    expect(await within(dialog).findByText(sentence)).toBeVisible();
    expect(screen.getByRole('dialog', { name: 'Who else sees Work' })).toBeVisible();
    expect(server.rules()).toEqual([]);
  });

  it('closes the dialog when a refusal shows the line is now locked, and reads Locked to parents', async () => {
    const server = visibilityServer({
      refusePut: 'calendar.feed.2',
      refuseWith: { status: 409, sentence: 'This is for the parents only and cannot be opened.' },
      lockOnRefusal: 'calendar.feed.2',
    });
    show();
    const dialog = await openEditor(['Calendars'], 'Work');
    await userEvent.click(within(dialog).getByRole('switch', { name: /Everyone/ }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(server.puts).toEqual(['calendar.feed.2']);
    expect(await line('Work').findByText('Locked to parents')).toBeVisible();
    expect(line('Work').queryByRole('button', { name: 'Change who sees Work' })).toBeNull();
    // Another line's editor does not carry the refusal.
    const other = await openEditor([], 'Family');
    expect(within(other).queryByText(/cannot be opened/)).toBeNull();
  });

  it('keeps a line with its own rule under a locked parent as locked by that parent, with no control', async () => {
    visibilityServer({
      locked: ['money.budget'],
      rulesToo: [
        { thing: 'money.group.kids', audience: 'people', personIds: [3], isLocked: false },
      ],
    });
    show();
    await userEvent.click(await screen.findByRole('button', { name: 'Open Budget' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Open Kids' }));
    expect(line('Budget').getByText('Locked to parents')).toBeVisible();
    expect(line('Kids').getAllByText('Locked by Budget')[0]).toBeVisible();
    expect(line('Kids').queryByRole('button', { name: 'Change who sees Kids' })).toBeNull();
    expect(line('Swimming').getByText('Locked by Budget')).toBeVisible();
  });
});
