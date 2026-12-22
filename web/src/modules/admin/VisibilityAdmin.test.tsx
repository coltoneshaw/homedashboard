import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { VisibilityRule, VisibleThing } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { VisibilityAdmin } from './VisibilityAdmin';

const bare: Omit<VisibleThing, 'effective'>[] = [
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
];

// What the server says is in force; these have no rules, so the thing's own isOpen.
const things: VisibleThing[] = bare.map((t) => ({
  ...t,
  effective: { audience: t.isOpen ? 'everyone' : 'parents', personIds: [] },
}));

/**
A server that keeps who sees what the way the real one does.
*/
function visibilityServer() {
  let rules: VisibilityRule[] = [];
  stubApi({
    'GET /visibility': () => ({ things, rules }),
    'PUT /visibility/{thing}': ({ path, body }) => {
      const thing = path['thing'] ?? '';
      rules = [
        ...rules.filter((rule) => rule.thing !== thing),
        { thing, audience: body.audience, personIds: body.personIds ?? [] },
      ];
      return { things, rules };
    },
    'DELETE /visibility/{thing}': ({ path }) => {
      rules = rules.filter((rule) => rule.thing !== path['thing']);
      return new Response(null, { status: 204 });
    },
  });
  return { rules: () => rules };
}

const line = (name: string) => within(screen.getByRole('treeitem', { name }));
const click = (name: string) => userEvent.click(screen.getByRole('button', { name }));

describe('VisibilityAdmin', () => {
  it('lists what each module keeps as it arranges it, marked only where it differs', async () => {
    visibilityServer();
    renderUi(<VisibilityAdmin />, { surface: 'admin' });
    // The calendars are the whole family's; the budget is the parents' and says nothing.
    await screen.findByRole('treeitem', { name: 'Calendars' });
    expect(line('Calendars').getByLabelText('Everyone')).toBeVisible();
    expect(line('Budget').queryByLabelText('Everyone')).toBeNull();
    expect(screen.getByText(/Parents see everything/)).toBeVisible();
    // What is under a line is folded away, and has what the line has.
    expect(screen.queryByRole('treeitem', { name: 'Family' })).toBeNull();
    await click('Open Calendars');
    expect(line('Family').queryByLabelText('Everyone')).toBeNull();
    await click('Open Budget');
    await click('Open Kids');
    expect(screen.getByRole('treeitem', { name: 'Swimming' })).toBeVisible();
  });

  it('gives one thing to a child, and puts it back', async () => {
    const server = visibilityServer();
    renderUi(<VisibilityAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Open Budget' }));
    await click('Open Kids');
    await click('Change who sees Swimming');
    const dialog = await screen.findByRole('dialog', { name: 'Who else sees Swimming' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Fi' }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.rules()).toEqual([
        { thing: 'money.category.swim', audience: 'people', personIds: [3] },
      ]);
    });
    // Saved, the dialog is gone and his face is on the line.
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(line('Swimming').getByText('F')).toBeInTheDocument();

    await click('Change who sees Swimming');
    const again = await screen.findByRole('dialog', { name: 'Who else sees Swimming' });
    await userEvent.click(within(again).getByRole('button', { name: 'Fi' }));
    await userEvent.click(within(again).getByRole('button', { name: 'Save' }));
    // What it would have anyway is kept as no rule at all.
    await waitFor(() => {
      expect(server.rules()).toEqual([]);
    });
  });

  it("keeps one calendar from the family while the rest stay everyone's", async () => {
    const server = visibilityServer();
    renderUi(<VisibilityAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Open Calendars' }));
    await click('Change who sees Work');
    const dialog = await screen.findByRole('dialog', { name: 'Who else sees Work' });
    await userEvent.click(within(dialog).getByRole('switch', { name: /Everyone/ }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.rules()).toEqual([
        { thing: 'calendar.feed.2', audience: 'parents', personIds: [] },
      ]);
    });
    expect(await line('Work').findByLabelText('Only parents')).toBeVisible();
  });

  it('gives several picked lines to a child in one go', async () => {
    const server = visibilityServer();
    renderUi(<VisibilityAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Open Budget' }));
    await click('Open Kids');
    await click('Pick several');
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pick Swimming' }));
    await userEvent.click(screen.getByRole('checkbox', { name: 'Pick Camp' }));
    await click('Edit the 2 picked');
    const dialog = await screen.findByRole('dialog', { name: 'Who else sees the 2 picked' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Wren' }));
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.rules().map((rule) => rule.thing)).toEqual([
        'money.category.swim',
        'money.category.camp',
      ]);
    });
    // Saved, picking is over.
    expect(screen.queryByRole('checkbox')).toBeNull();
  });
});
