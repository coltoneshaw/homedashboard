import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Project } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { project, projectGuest, session } from '@/test/wireFixtures';
import { parseComing } from './coming';
import { ComingTile } from './ComingTile';

const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });
const kid = () => session({ kind: 'pin', canAdmin: false, personId: 3, role: 'kid' });

function draw(guests: Project['guests'], reader: () => ReturnType<typeof session>) {
  stubApi({
    'GET /session': reader,
    'GET /projects': () => ({
      projects: [project({ id: 4, boardKey: 'game', ...(guests && { guests }) })],
    }),
    'GET /contacts': () => ({ contacts: [] }),
  });
  renderUi(<ComingTile settings={{ boardKey: 'game' }} size="2x1" />);
}

const many = Array.from({ length: 5 }, (_, index) =>
  projectGuest({ contactId: index + 1, name: `Guest ${String(index + 1)}` }),
);

describe('the Coming tile', () => {
  it.each([
    { who: 'a parent', isParent: true },
    { who: 'a kid', isParent: false },
  ])('names the guests to $who', async ({ isParent }) => {
    draw([projectGuest()], isParent ? parent : kid);
    expect(await screen.findByText('Grandma Rose')).toBeInTheDocument();
  });

  it('says nobody yet with no guests', async () => {
    draw(undefined, kid);
    expect(await screen.findByText('Nobody yet')).toBeInTheDocument();
  });

  it('names whole rows and counts the rest', async () => {
    draw(many, kid);
    expect(await screen.findByText('Guest 3')).toBeInTheDocument();
    expect(screen.queryByText('Guest 4')).not.toBeInTheDocument();
    expect(screen.getByText('+2 more')).toBeInTheDocument();
  });

  it('opens the whole list, read only, for a kid', async () => {
    const user = userEvent.setup();
    draw(many, kid);
    await user.click(await screen.findByRole('button', { name: 'Open Coming full screen' }));
    const dialog = await screen.findByRole('dialog', { name: 'Coming' });
    expect(within(dialog).getByText('Guest 5')).toBeInTheDocument();
    expect(within(dialog).queryByRole('button', { name: /Guest/ })).not.toBeInTheDocument();
  });

  it('opens the Guests dialog for a parent', async () => {
    const user = userEvent.setup();
    draw([projectGuest()], parent);
    await user.click(await screen.findByRole('button', { name: 'Open Coming full screen' }));
    expect(await screen.findByRole('dialog', { name: 'Guests' })).toBeInTheDocument();
  });

  it.each([
    { raw: { boardKey: 'game' }, key: 'game' },
    { raw: { boardKey: 7 }, key: '' },
    { raw: null, key: '' },
  ])('reads its settings without throwing', ({ raw, key }) => {
    expect(parseComing(raw).boardKey).toBe(key);
  });
});
