import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { PersonDetail, PersonInput } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { PeopleAdmin } from './PeopleAdmin';

/**
A server that keeps the family the way the real one does.
*/
function familyServer() {
  let people: PersonDetail[] = [
    {
      id: 1,
      name: 'Colton',
      initial: 'C',
      color: '#9ec9ff',
      role: 'parent',
      hasPin: true,
      sortOrder: 0,
      active: true,
      boardLocked: false,
    },
    {
      id: 2,
      name: 'Haley',
      initial: 'H',
      color: '#ffb3d1',
      role: 'parent',
      hasPin: true,
      sortOrder: 0,
      active: true,
      boardLocked: false,
    },
    {
      id: 3,
      name: 'Philip',
      initial: 'P',
      color: '#9be7b8',
      role: 'kid',
      birthday: '2015-05-02',
      hasPin: false,
      sortOrder: 1,
      active: true,
      boardLocked: false,
    },
  ];
  const sent: string[] = [];
  const put = (id: number) => (asked: { body: PersonInput }) => {
    const input = asked.body;
    people = people.map((person) =>
      person.id === id ? { ...person, ...input, boardLocked: input.boardLocked ?? false } : person,
    );
    if (input.boardLocked === true) sent.push(`lock the page of ${input.name}`);
    sent.push(`change ${input.name}`);
    return people.find((person) => person.id === id) ?? refuse(404, 'Nobody by that id.');
  };
  stubApi({
    'GET /session': () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' }),
    'GET /people/details': () => ({ people }),
    'POST /people': ({ body }) => {
      const input = body;
      const made = { ...input, id: 9, hasPin: false, boardLocked: input.boardLocked ?? false };
      people = [...people, made];
      sent.push(
        `add ${input.name} as ${input.role}, ${input.initial}, place ${String(input.sortOrder)}`,
      );
      return made;
    },
    'PUT /people/{id}': put(3),
    'PUT /people/{id}/pin': ({ body }) => {
      const { pin } = body;
      if (pin === '1234') {
        return refuse(409, 'Someone else already has that PIN.');
      }
      people = people.map((person) => (person.id === 9 ? { ...person, hasPin: true } : person));
      sent.push(`pin for 9`);
      return new Response(null, { status: 204 });
    },
    'DELETE /people/{id}/pin': () => {
      people = people.map((person) => (person.id === 1 ? { ...person, hasPin: false } : person));
      sent.push('no pin for 1');
      return new Response(null, { status: 204 });
    },
    'DELETE /people/{id}': () => {
      people = people.filter((person) => person.id !== 3);
      sent.push('remove 3');
      return new Response(null, { status: 204 });
    },
  });
  return sent;
}

const row = (name: string) => within(screen.getByRole('row', { name: new RegExp(name) }));

describe('PeopleAdmin', () => {
  it('offers a new person only the colours nobody has', async () => {
    familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a person' }));
    await userEvent.click(screen.getByRole('textbox', { name: /Colour/ }));
    // Colton is sky and Philip is mint; pink and lilac are free.
    expect(await screen.findByRole('button', { name: '#cbb8ff' })).toBeVisible();
    expect(screen.queryByRole('button', { name: '#9ec9ff' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: '#9be7b8' })).not.toBeInTheDocument();
  });

  it('shows the family the server keeps', async () => {
    familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    expect(await screen.findByRole('row', { name: /Colton/ })).toBeVisible();
    expect(row('Colton').getByText('Adult')).toBeVisible();
    expect(row('Colton').getByText('PIN set')).toBeVisible();
    expect(row('Philip').getByText('2015-05-02')).toBeVisible();
    expect(row('Philip').getByText('No PIN')).toBeVisible();
  });

  it('adds a person, then their PIN, and says why when the PIN is taken', async () => {
    const sent = familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a person' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.type(form.getByLabelText(/Name/), 'winston');
    await userEvent.type(form.getByLabelText(/New PIN/), '1234');
    await userEvent.click(form.getByRole('button', { name: /Add|Save/ }));

    // The person is kept even though their PIN was refused.
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Someone else already has that PIN.',
    );
    expect(await screen.findByRole('row', { name: /winston/ })).toBeVisible();
    expect(sent).toEqual(['add winston as kid, W, place 3']);
  });

  it("locks a kid's own page, and offers no lock for an adult", async () => {
    const sent = familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Philip' }));
    const form = within(await screen.findByRole('dialog'));
    // A kid arranges their own page until a parent says otherwise.
    const lock = form.getByRole('switch', { name: /^Can arrange their own page/ });
    expect(lock).toBeChecked();
    await userEvent.click(lock);
    // An adult always arranges, so there is nothing to switch.
    await userEvent.selectOptions(form.getByLabelText('Adult or kid'), 'Adult');
    expect(form.queryByRole('switch', { name: /^Can arrange their own page/ })).toBeNull();
    await userEvent.selectOptions(form.getByLabelText('Adult or kid'), 'Kid');
    await userEvent.click(form.getByRole('button', { name: /Save/ }));
    await screen.findByRole('button', { name: 'Edit Philip' });
    expect(sent).toEqual(['lock the page of Philip', 'change Philip']);
  });

  it('changes a person, removes a PIN and removes a person', async () => {
    const sent = familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Philip' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.selectOptions(form.getByLabelText('Adult or kid'), 'Adult');
    await userEvent.click(form.getByRole('button', { name: /Save/ }));
    expect(await row('Philip').findByText('Adult')).toBeVisible();

    // Another parent's PIN is theirs alone to change, so it is not offered.
    expect(
      screen.queryByRole('button', { name: 'Remove the PIN of Haley' }),
    ).not.toBeInTheDocument();
    await userEvent.click(await screen.findByRole('button', { name: 'Remove the PIN of Colton' }));
    expect(await row('Colton').findByText('No PIN')).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Remove Philip' }));
    await userEvent.click(
      within(await screen.findByRole('dialog')).getByRole('button', { name: /Remove/ }),
    );
    expect(sent).toEqual(['change Philip', 'no pin for 1', 'remove 3']);
  });
});
