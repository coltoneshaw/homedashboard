import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import { choreJob } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { choresModule } from '../module';

type Who = 'parent' | 'kid' | 'wall' | 'nobody';

// In the seed family Jo is 2, Fi is 3 and Wren is 4; Fi and Wren are kids.
function show(defaults: readonly Placement[], who: Who, api = choresStubs(), personId?: number) {
  function Harness() {
    return <BoardPage board="tilehost" title="Host" defaults={defaults} />;
  }
  const host = defineModule({
    id: 'tilehost',
    name: 'Host',
    routes: [{ path: '/host', Component: Harness }],
  });
  return renderModule(host, {
    at: '/host',
    beside: [choresModule],
    api,
    who,
    ...(personId !== undefined && { personId }),
  });
}

const person = (personId: number): Placement => ({
  id: `chores.person:${String(personId)}`,
  widget: 'chores.person',
  size: '2x1',
  settings: { personId },
});
const grabs: Placement = { id: 'chores.grabs', widget: 'chores.grabs', size: '1x1' };

describe('the + job button', () => {
  it.each<{ who: Who; personId?: number; sees: boolean }>([
    { who: 'parent', sees: true },
    { who: 'kid', personId: 3, sees: false },
    { who: 'wall', sees: false },
    { who: 'nobody', sees: false },
  ])('is drawn for $who: $sees', async ({ who, personId, sees }) => {
    show([person(3), grabs], who, choresStubs(), personId);
    expect(await screen.findByRole('heading', { name: 'Fi' })).toBeVisible();
    expect(screen.queryAllByRole('button', { name: /^Add job for/ })).toHaveLength(sees ? 2 : 0);
  });

  it('opens the form for that person, and for anyone on Up for grabs', async () => {
    show([person(3), grabs], 'parent');
    await userEvent.click(await screen.findByRole('button', { name: 'Add job for Fi' }));
    let dialog = await screen.findByRole('dialog', { name: 'Add job' });
    expect(within(dialog).getByLabelText('Who')).toHaveDisplayValue('Fi');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
    await userEvent.click(screen.getByRole('button', { name: 'Add job for anyone' }));
    dialog = await screen.findByRole('dialog', { name: 'Add job' });
    expect(within(dialog).getByLabelText('Who')).toHaveDisplayValue('Anyone');
  });

  it('adds the job for that person through the server and closes', async () => {
    const post = vi.fn((_request: { body: unknown }) =>
      choreJob({ id: 99, title: 'Wash the car' }),
    );
    show([person(3)], 'parent', { ...choresStubs(), 'POST /chores/jobs': post });
    await userEvent.click(await screen.findByRole('button', { name: 'Add job for Fi' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add job' });
    await userEvent.type(within(dialog).getByRole('textbox', { name: /Job/ }), 'Wash the car');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(post).toHaveBeenCalledOnce();
    expect(post.mock.calls[0]?.[0]).toMatchObject({
      body: { title: 'Wash the car', personId: 3 },
    });
    expect(screen.queryByRole('dialog', { name: 'Add job' })).toBeNull();
  });

  it("shows the server's sentence and keeps the form when it refuses", async () => {
    show([person(3)], 'parent', {
      ...choresStubs(),
      'POST /chores/jobs': () => refuse(422, 'That job is already on the list.'),
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Add job for Fi' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add job' });
    await userEvent.type(within(dialog).getByRole('textbox', { name: /Job/ }), 'Feed the cat');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('That job is already on the list.')).toBeVisible();
  });
});

describe('a name on a person tile', () => {
  it.each<{ who: Who; personId?: number; tile: number; isLink: boolean }>([
    { who: 'parent', tile: 3, isLink: true },
    { who: 'parent', tile: 4, isLink: true },
    { who: 'kid', personId: 3, tile: 3, isLink: true },
    { who: 'kid', personId: 3, tile: 4, isLink: false },
    { who: 'wall', tile: 3, isLink: false },
    { who: 'nobody', tile: 3, isLink: false },
  ])('$who ($personId) on tile $tile: link is $isLink', async ({ who, personId, tile, isLink }) => {
    show([person(tile)], who, choresStubs(), personId);
    const name = tile === 3 ? 'Fi' : 'Wren';
    expect(await screen.findByRole('heading', { name })).toBeVisible();
    const link = screen.queryByRole('link', { name });
    if (isLink) expect(link).toHaveAttribute('href', `/me/${String(tile)}`);
    else expect(link).toBeNull();
  });
});
