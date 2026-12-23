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
    expect(screen.queryAllByRole('button', { name: /^Add a job / })).toHaveLength(sees ? 2 : 0);
  });

  it('opens the form for that person, and for anyone on Up for grabs', async () => {
    show([person(3), grabs], 'parent');
    await userEvent.click(await screen.findByRole('button', { name: 'Add a job for Fi' }));
    let dialog = await screen.findByRole('dialog', { name: 'Add job' });
    expect(within(dialog).getByLabelText('Who')).toHaveDisplayValue('Fi');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }));
    await userEvent.click(screen.getByRole('button', { name: 'Add a job anyone can do' }));
    dialog = await screen.findByRole('dialog', { name: 'Add job' });
    expect(within(dialog).getByLabelText('Who')).toHaveDisplayValue('Anyone');
  });

  it.each<{ from: string; tiles: Placement[]; open: string; body: object; hasPerson: boolean }>([
    {
      from: "Fi's tile",
      tiles: [person(3)],
      open: 'Add a job for Fi',
      body: { personId: 3 },
      hasPerson: true,
    },
    {
      from: 'Up for grabs',
      tiles: [grabs],
      open: 'Add a job anyone can do',
      body: {},
      hasPerson: false,
    },
  ])(
    'adds the job from $from through the server and closes',
    async ({ tiles, open, body, hasPerson }) => {
      const post = vi.fn((_request: { body: unknown }) =>
        choreJob({ id: 99, title: 'Wash the car' }),
      );
      show(tiles, 'parent', { ...choresStubs(), 'POST /chores/jobs': post });
      await userEvent.click(await screen.findByRole('button', { name: open }));
      const dialog = await screen.findByRole('dialog', { name: 'Add job' });
      await userEvent.type(within(dialog).getByRole('textbox', { name: /Job/ }), 'Wash the car');
      await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
      expect(post).toHaveBeenCalledOnce();
      const sent = post.mock.calls[0]?.[0].body;
      expect(sent).toMatchObject({ title: 'Wash the car', ...body });
      if (!hasPerson) expect(sent).not.toHaveProperty('personId');
      expect(screen.queryByRole('dialog', { name: 'Add job' })).toBeNull();
    },
  );

  it.each([
    { status: 422, sentence: 'That job is already on the list.', more: {} },
    { status: 403, sentence: 'Only a parent can add a job.', more: { code: 'parent_needed' } },
  ])(
    'shows the sentence and keeps the title when the server says $status',
    async ({ status, sentence, more }) => {
      show([person(3)], 'parent', {
        ...choresStubs(),
        'POST /chores/jobs': () => refuse(status, sentence, more),
      });
      await userEvent.click(await screen.findByRole('button', { name: 'Add a job for Fi' }));
      const dialog = await screen.findByRole('dialog', { name: 'Add job' });
      await userEvent.type(within(dialog).getByRole('textbox', { name: /Job/ }), 'Feed the cat');
      await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
      expect(await within(dialog).findByText(sentence)).toBeVisible();
      expect(within(dialog).getByRole('textbox', { name: /Job/ })).toHaveValue('Feed the cat');
    },
  );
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
