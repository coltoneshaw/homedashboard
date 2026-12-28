import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { PersonDetail, PersonInput } from '@/lib/wire';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { personDetail, session } from '@/test/wireFixtures';
import { AdminPage } from './AdminPage';
import { PeopleAdmin } from './PeopleAdmin';

/**
A server that keeps the family the way the real one does.
*/
/**
How many deletes the family server refuses before it lets one through.
*/
const refusals = { delete: 0, pin: 0, save: 0, clear: 0, onlyThem: false, lastParent: false };

const lastParent = 'At least one parent has to be able to sign in.';

/**
The last body a save sent.
*/
const last: { saved?: PersonInput } = {};

/*
The family as these tests know it: no birthday or sign-in unless a row names one.
*/
function member(overrides: Partial<PersonDetail>): PersonDetail {
  const made = personDetail();
  delete made.birthday;
  delete made.ssoSubject;
  return { ...made, ...overrides };
}

function familyServer(sam: Partial<PersonDetail> = {}) {
  let people: PersonDetail[] = [
    member({
      id: 1,
      name: 'Alex',
      initial: 'A',
      color: '#9ec9ff',
      role: 'parent',
      hasPin: true,
      sortOrder: 0,
      active: true,
      boardLocked: false,
    }),
    member({
      id: 2,
      name: 'Jo',
      initial: 'J',
      color: '#ffb3d1',
      role: 'parent',
      hasPin: true,
      sortOrder: 0,
      active: true,
      boardLocked: false,
    }),
    member({
      id: 3,
      name: 'Fi',
      initial: 'F',
      color: '#9be7b8',
      role: 'kid',
      birthday: '2015-05-02',
      hasPin: false,
      sortOrder: 1,
      active: true,
      boardLocked: false,
    }),
    // A parent who signs in only through the household's sign-in.
    member({
      id: 4,
      name: 'Sam',
      initial: 'S',
      color: '#ffd8a8',
      role: 'parent',
      ssoSubject: 'sam',
      hasPin: false,
      sortOrder: 2,
      active: true,
      boardLocked: false,
      ...sam,
    }),
  ];
  const sent: string[] = [];
  refusals.delete = 0;
  refusals.pin = 0;
  refusals.save = 0;
  refusals.clear = 0;
  refusals.onlyThem = false;
  refusals.lastParent = false;
  delete last.saved;
  const put = (asked: { path: Readonly<Record<string, string>>; body: PersonInput }) => {
    if (refusals.save > 0) return refuse(409, 'Someone else has that color.');
    const input = asked.body;
    if (refusals.onlyThem) return refuse(403, `Only ${input.name} can change this.`);
    if (refusals.lastParent) return refuse(409, lastParent);
    last.saved = input;
    const id = Number(asked.path['id']);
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
    'PUT /people/{id}': put,
    'PUT /people/{id}/pin': ({ body }) => {
      const { pin } = body;
      sent.push(`pin ${pin}`);
      if (pin === '1234') {
        return refuse(409, 'Someone else already has that PIN.');
      }
      people = people.map((person) => (person.id === 9 ? { ...person, hasPin: true } : person));

      return new Response(null, { status: 204 });
    },
    'DELETE /people/{id}/pin': ({ path, headers }) => {
      if (refusals.lastParent) return refuse(409, lastParent);
      if (refusals.clear === 1) return refuse(409, 'Alex is the last parent with a PIN.');
      if (refusals.clear === 2 && !headers.has('X-Parent-Pin')) {
        return refuse(403, 'This needs a parent.', { type: 'parent_needed' });
      }
      const id = Number(path['id']);
      people = people.map((person) => (person.id === id ? { ...person, hasPin: false } : person));
      sent.push(`no pin for ${String(id)}`);
      return new Response(null, { status: 204 });
    },
    'DELETE /people/{id}': () => {
      if (refusals.lastParent) return refuse(409, lastParent);
      if (refusals.delete > 0) {
        refusals.delete -= 1;
        return refuse(409, 'Fi still has chores. Move them first.');
      }
      people = people.filter((person) => person.id !== 3);
      sent.push('remove 3');
      return new Response(null, { status: 204 });
    },
  });
  return sent;
}

const row = (name: string) => within(screen.getByRole('row', { name: new RegExp(name) }));

/**
Says yes to the question that asks before someone is signed out, and gives it
back to look in.
*/
async function answer(title: string, yes: string) {
  const question = within(await screen.findByRole('dialog', { name: title }));
  await userEvent.click(question.getByRole('button', { name: yes }));
  return question;
}

/**
What a parent does on Jo's row, signed in as Alex, up to the question.
*/
const onJo = {
  'Remove PIN': async () => {
    await userEvent.click(await screen.findByRole('button', { name: 'Remove the PIN of Jo' }));
  },
  'Set PIN': async () => {
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Jo' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.type(form.getByLabelText(/New PIN/), '5678');
    await userEvent.click(form.getByRole('button', { name: /Save/ }));
  },
  'change the role': async () => {
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Jo' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.selectOptions(form.getByLabelText('Adult or kid'), 'Kid');
    await userEvent.click(form.getByRole('button', { name: /Save/ }));
  },
};

describe('PeopleAdmin', () => {
  it('offers a new person only the colors nobody has', async () => {
    familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a person' }));
    // Alex is sky and Fi is mint; pink and lilac are free.
    expect(await screen.findByRole('radio', { name: 'Lilac' })).toBeVisible();
    expect(screen.getByRole('radio', { name: 'Pink' })).toBeVisible();
    expect(screen.queryByRole('radio', { name: 'Sky' })).not.toBeInTheDocument();
    expect(screen.queryByRole('radio', { name: 'Mint' })).not.toBeInTheDocument();
  });

  it('shows the family the server keeps', async () => {
    familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    expect(await screen.findByRole('row', { name: /Alex/ })).toBeVisible();
    expect(row('Alex').getByText('Adult')).toBeVisible();
    expect(row('Alex').getByText('PIN set')).toBeVisible();
    expect(row('Fi').getByText('2015-05-02')).toBeVisible();
    expect(row('Fi').getByText('No PIN')).toBeVisible();
  });

  it('adds a person, then their PIN, and says why when the PIN is taken', async () => {
    const sent = familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a person' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.type(form.getByLabelText(/Name/), 'wren');
    await userEvent.type(form.getByLabelText(/New PIN/), '1234');
    await userEvent.click(form.getByRole('button', { name: /Add|Save/ }));

    // The person is kept even though their PIN was refused, and the form closes.
    expect(await screen.findByText(/wren was added. Their PIN was not set./)).toHaveTextContent(
      'Someone else already has that PIN.',
    );
    expect(await screen.findByRole('row', { name: /wren/ })).toBeVisible();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(row('wren').getByText('No PIN')).toBeVisible();
    // Pressing Save again is not possible, so there is one person, not two.
    expect(sent).toEqual(['add wren as kid, W, place 4', 'pin 1234']);
  });

  it("locks a kid's own page, and offers no lock for an adult", async () => {
    const sent = familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Fi' }));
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
    await screen.findByRole('button', { name: 'Edit Fi' });
    expect(sent).toEqual(['lock the page of Fi', 'change Fi']);
  });

  it("sends back a proxy-only parent's sign-in name and whether they are active", async () => {
    familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Sam' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.click(form.getByRole('radio', { name: 'Lilac' }));
    await userEvent.click(form.getByRole('button', { name: /Save/ }));
    await waitFor(() => {
      expect(last.saved).toBeDefined();
    });
    expect(last.saved).toMatchObject({
      name: 'Sam',
      role: 'parent',
      ssoSubject: 'sam',
      active: true,
    });
    expect(last.saved?.color).not.toBe('#ffd8a8');
  });

  it('keeps a person inactive and the letter on their face when something else is edited', async () => {
    familyServer({ active: false, initial: 'SM' });
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Sam' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.click(form.getByRole('radio', { name: 'Lilac' }));
    await userEvent.click(form.getByRole('button', { name: /Save/ }));
    await waitFor(() => {
      expect(last.saved).toBeDefined();
    });
    expect(last.saved).toMatchObject({ active: false, initial: 'SM' });
  });

  it("makes the letter from the name again when it was the name's own", async () => {
    familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Sam' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.clear(form.getByLabelText(/Name/));
    await userEvent.type(form.getByLabelText(/Name/), 'zed');
    await userEvent.click(form.getByRole('button', { name: /Save/ }));
    await waitFor(() => {
      expect(last.saved).toBeDefined();
    });
    expect(last.saved).toMatchObject({ name: 'zed', initial: 'Z' });
  });

  it("shows the server's sentence in the form when a change is another parent's alone", async () => {
    familyServer();
    refusals.onlyThem = true;
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Sam' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.click(form.getByRole('radio', { name: 'Lilac' }));
    await userEvent.click(form.getByRole('button', { name: /Save/ }));
    expect(await form.findByText('Only Sam can change this.')).toBeVisible();
    expect(screen.getByRole('dialog')).toBeVisible();
  });

  it('changes a person, removes a PIN and removes a person', async () => {
    const sent = familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Fi' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.selectOptions(form.getByLabelText('Adult or kid'), 'Adult');
    await userEvent.click(form.getByRole('button', { name: /Save/ }));
    await answer("Change Fi's role?", 'Save');
    expect(await row('Fi').findByText('Adult')).toBeVisible();

    await userEvent.click(await screen.findByRole('button', { name: 'Remove the PIN of Alex' }));
    await answer("Remove Alex's PIN?", 'Remove PIN');
    expect(await row('Alex').findByText('No PIN')).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Remove Fi' }));
    await userEvent.click(
      within(await screen.findByRole('dialog')).getByRole('button', { name: /Remove/ }),
    );
    expect(sent).toEqual(['change Fi', 'no pin for 1', 'remove 3']);
  });

  it.each([
    { action: 'Remove PIN', title: "Remove Jo's PIN?", yes: 'Remove PIN', sends: 'no pin for 2' },
    { action: 'Set PIN', title: "Change Jo's PIN?", yes: 'Save', sends: 'pin 5678' },
    { action: 'change the role', title: "Change Jo's role?", yes: 'Save', sends: 'change Jo' },
  ] as const)(
    "lets a parent $action on the other parent's row, after saying Jo is signed out",
    async ({ action, title, yes, sends }) => {
      const sent = familyServer();
      renderUi(<PeopleAdmin />, { surface: 'admin' });
      await onJo[action]();
      const question = within(await screen.findByRole('dialog', { name: title }));
      expect(question.getByText('Jo is signed out everywhere.')).toBeVisible();
      expect(sent).toEqual([]);
      await userEvent.click(question.getByRole('button', { name: yes }));
      await waitFor(() => {
        expect(sent).toContain(sends);
      });
    },
  );

  it.each([
    { action: 'Remove PIN', title: "Remove Jo's PIN?", yes: 'Remove PIN' },
    { action: 'change the role', title: "Change Jo's role?", yes: 'Save' },
  ] as const)(
    'shows why no parent could sign in after $action, in the question',
    async ({ action, title, yes }) => {
      const sent = familyServer();
      refusals.lastParent = true;
      renderUi(<PeopleAdmin />, { surface: 'admin' });
      await onJo[action]();
      const question = await answer(title, yes);
      expect(await question.findByText(lastParent)).toBeVisible();
      expect(sent).toEqual([]);
    },
  );

  it('shows why no parent could sign in after a delete, in the question', async () => {
    const sent = familyServer();
    refusals.lastParent = true;
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Jo' }));
    const question = await answer('Remove Jo?', 'Remove');
    expect(await question.findByText(lastParent)).toBeVisible();
    expect(sent).toEqual([]);
  });

  it('keeps the form open as it was when the question is put away', async () => {
    const sent = familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await onJo['change the role']();
    await answer("Change Jo's role?", 'Keep it');
    const form = within(await screen.findByRole('dialog', { name: /Edit Jo/ }));
    expect(await form.findByText('Nothing was changed.')).toBeVisible();
    expect(sent).toEqual([]);
  });

  it('says why a person was not removed, in the question, and removes on a second try', async () => {
    const sent = familyServer();
    refusals.delete = 1;
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Remove Fi' }));
    const question = await screen.findByRole('dialog', { name: 'Remove Fi?' });
    await userEvent.click(within(question).getByRole('button', { name: 'Remove' }));
    expect(
      await within(question).findByText('Fi still has chores. Move them first.'),
    ).toBeVisible();
    expect(sent).not.toContain('remove 3');
    await userEvent.click(within(question).getByRole('button', { name: 'Remove' }));
    await waitFor(() => {
      expect(sent).toContain('remove 3');
    });
  });

  it('shows the server sentence in the question when a PIN cannot be removed', async () => {
    const sent = familyServer();
    refusals.clear = 1;
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Remove the PIN of Alex' }));
    const question = await answer("Remove Alex's PIN?", 'Remove PIN');
    expect(await question.findByText('Alex is the last parent with a PIN.')).toBeVisible();
    expect(sent).not.toContain('no pin for 1');
  });

  it("asks for a parent's PIN when removing a PIN is refused for one, and sends it again", async () => {
    const sent = familyServer();
    refusals.clear = 2;
    renderUi(<AdminPage />, { route: '/people', surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Remove the PIN of Alex' }));
    await answer("Remove Alex's PIN?", 'Remove PIN');
    const pad = within(await screen.findByRole('dialog', { name: "A parent's PIN" }));
    for (const digit of '4321') await userEvent.click(pad.getByRole('button', { name: digit }));
    await userEvent.click(pad.getByRole('button', { name: 'OK' }));
    await waitFor(() => {
      expect(sent).toContain('no pin for 1');
    });
  });

  it('keeps the form open with the server sentence when a save is refused', async () => {
    const sent = familyServer();
    refusals.save = 1;
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Fi' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.click(form.getByRole('radio', { name: 'Lilac' }));
    await userEvent.click(form.getByRole('button', { name: /Save/ }));
    expect(await form.findByText('Someone else has that color.')).toBeVisible();
    expect(screen.getByRole('dialog')).toBeVisible();
    expect(sent).toEqual([]);
  });

  it('sends a PIN typed on an edit after the save', async () => {
    const sent = familyServer();
    renderUi(<PeopleAdmin />, { surface: 'admin' });
    await userEvent.click(await screen.findByRole('button', { name: 'Edit Fi' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.type(form.getByLabelText(/New PIN/), '5678');
    await userEvent.click(form.getByRole('button', { name: /Save/ }));
    await answer("Change Fi's PIN?", 'Save');
    await waitFor(() => {
      expect(sent).toEqual(['change Fi', 'pin 5678']);
    });
  });
});
