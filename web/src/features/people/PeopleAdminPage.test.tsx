import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { PersonDetail, Session } from '@/lib/wire';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { personDetail } from '@/test/wireFixtures';
import { PeopleAdminPage } from './PeopleAdminPage';

/**
Colton, signed in with his PIN: the parent doing the admin in these tests.
*/
const AS_COLTON: Partial<Session> = { kind: 'pin', personId: 1, role: 'parent', canAdmin: true };

const HALEY = personDetail({
  id: 2,
  name: 'Haley',
  initial: 'H',
  color: '#ffb3d4',
  birthday: '1989-06-21',
  ssoSubject: 'haley',
  sortOrder: 2,
});

// A kid has no birthday on file and no sign-in, so those fields are absent.
const PHILIP: PersonDetail = {
  id: 3,
  name: 'Philip',
  initial: 'P',
  color: '#9be7b8',
  role: 'kid',
  hasPin: false,
  sortOrder: 3,
  active: true,
};

function family(): PersonDetail[] {
  return [personDetail(), HALEY, PHILIP];
}

function renderPage() {
  return renderUi(<PeopleAdminPage />, { theme: 'admin', session: AS_COLTON });
}

function refusal(status: number, title: string, detail: string) {
  return json({ title, status, detail }, status);
}

describe('PeopleAdminPage', () => {
  it('lists everyone with their role, birthday, sign-in name and whether they have a PIN', async () => {
    stubApi({ 'GET /api/v1/people/details': () => json({ people: family() }) });
    renderPage();

    const colton = await screen.findByRole('row', { name: /Colton/ });
    expect(colton).toHaveTextContent('Parent');
    expect(colton).toHaveTextContent('March 9');
    expect(colton).toHaveTextContent('colton');
    expect(colton).toHaveTextContent('Has a PIN');
    expect(within(colton).getByRole('img', { name: "Colton's colour" })).toBeInTheDocument();

    const philip = screen.getByRole('row', { name: /Philip/ });
    expect(philip).toHaveTextContent('Kid');
    expect(philip).toHaveTextContent('No PIN');
  });

  it('marks someone who is switched off', async () => {
    stubApi({
      'GET /api/v1/people/details': () => json({ people: [{ ...PHILIP, active: false }] }),
    });
    renderPage();
    expect(await screen.findByRole('row', { name: /Philip/ })).toHaveTextContent('Not on the wall');
  });

  it('says so when there is nobody', async () => {
    stubApi({ 'GET /api/v1/people/details': () => json({ people: [] }) });
    renderPage();
    expect(await screen.findByText('Nobody here yet. Add the first person.')).toBeInTheDocument();
    expect(screen.queryByRole('table')).not.toBeInTheDocument();
  });

  it('shows the error when the list cannot be loaded', async () => {
    stubApi({
      'GET /api/v1/people/details': () => refusal(500, 'Internal Server Error', 'internal error'),
    });
    renderPage();
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Could not load the people');
    expect(alert).toHaveTextContent('internal error');
  });

  it('adds a person, with the initial following the name and the next place in the order', async () => {
    const people = family();
    const sent: unknown[] = [];
    stubApi({
      'GET /api/v1/people/details': () => json({ people }),
      'POST /api/v1/people': ({ body }) => {
        sent.push(body);
        const grandma: PersonDetail = {
          id: 9,
          name: 'Grandma',
          initial: 'G',
          color: '#9ec9ff',
          role: 'kid',
          hasPin: false,
          sortOrder: 4,
          active: true,
        };
        people.push(grandma);
        return json(grandma, 201);
      },
    });
    renderPage();
    await screen.findByRole('row', { name: /Colton/ });

    await userEvent.click(screen.getByRole('button', { name: 'Add a person' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a person' });
    await userEvent.type(within(dialog).getByRole('textbox', { name: /^Name/ }), 'Grandma');
    expect(within(dialog).getByRole('textbox', { name: /^Initial/ })).toHaveValue('G');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Add person' }));

    expect(await screen.findByRole('row', { name: /Grandma/ })).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(sent).toEqual([
      { name: 'Grandma', initial: 'G', color: '#9ec9ff', role: 'kid', sortOrder: 4, active: true },
    ]);
  });

  it('does not send a person with no name', async () => {
    stubApi({ 'GET /api/v1/people/details': () => json({ people: family() }) });
    renderPage();
    await screen.findByRole('row', { name: /Colton/ });
    await userEvent.click(screen.getByRole('button', { name: 'Add a person' }));
    const dialog = await screen.findByRole('dialog');
    // Nothing is stubbed for POST: a request would fail the test by name.
    await userEvent.click(within(dialog).getByRole('button', { name: 'Add person' }));
    expect(await within(dialog).findByText('Give them a name')).toBeInTheDocument();
  });

  it('changes a person and keeps what the form did not touch', async () => {
    const sent: unknown[] = [];
    stubApi({
      'GET /api/v1/people/details': () => json({ people: family() }),
      'PUT /api/v1/people/3': ({ body }) => {
        sent.push(body);
        return json({ ...PHILIP, name: 'Phil' });
      },
    });
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Change Philip' }));
    const dialog = await screen.findByRole('dialog', { name: 'Change Philip' });
    const name = within(dialog).getByRole('textbox', { name: /^Name/ });
    await userEvent.clear(name);
    await userEvent.type(name, 'Phil');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));

    await screen.findByRole('row', { name: /Colton/ });
    // The initial stays P: only a new person's follows the name.
    expect(sent).toEqual([
      { name: 'Phil', initial: 'P', color: '#9be7b8', role: 'kid', sortOrder: 3, active: true },
    ]);
  });

  it('says only the other parent can change their PIN, and offers nothing to type it in', async () => {
    stubApi({ 'GET /api/v1/people/details': () => json({ people: family() }) });
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: "Haley's PIN" }));

    const dialog = await screen.findByRole('dialog', { name: "Haley's PIN" });
    expect(within(dialog).getByText('Only Haley can change this.')).toBeInTheDocument();
    expect(dialog).toHaveTextContent('homedashboard pin reset Haley');
    expect(within(dialog).queryByLabelText(/PIN/)).not.toBeInTheDocument();
    expect(within(dialog).queryByRole('button', { name: 'Save PIN' })).not.toBeInTheDocument();
  });

  it("locks the other parent's role and sign-in name, and still lets their name change", async () => {
    stubApi({ 'GET /api/v1/people/details': () => json({ people: family() }) });
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: 'Change Haley' }));

    const dialog = await screen.findByRole('dialog', { name: 'Change Haley' });
    expect(within(dialog).getByRole('combobox', { name: /^Role/ })).toBeDisabled();
    expect(within(dialog).getByRole('textbox', { name: /^Sign-in name/ })).toBeDisabled();
    expect(within(dialog).getAllByText('Only Haley can change this.')).toHaveLength(2);
    expect(within(dialog).getByRole('textbox', { name: /^Name/ })).toBeEnabled();
  });

  it("shows the server's sentence when it refuses a change with a 403", async () => {
    // The list is a moment old: it says Haley has no PIN, the server knows she has.
    stubApi({
      'GET /api/v1/people/details': () => json({ people: [{ ...HALEY, hasPin: false }] }),
      'PUT /api/v1/people/2/pin': () => refusal(403, 'Forbidden', 'Only Haley can change this.'),
    });
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: "Haley's PIN" }));
    const dialog = await screen.findByRole('dialog', { name: "Haley's PIN" });
    await userEvent.type(within(dialog).getByLabelText('PIN'), '2468');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save PIN' }));

    const alert = await within(dialog).findByRole('alert');
    expect(alert).toHaveTextContent('Only Haley can change this.');
  });

  it("sets a kid's PIN", async () => {
    const people = family();
    const sent: unknown[] = [];
    stubApi({
      'GET /api/v1/people/details': () => json({ people }),
      'PUT /api/v1/people/3/pin': ({ body }) => {
        sent.push(body);
        people[2] = { ...PHILIP, hasPin: true };
        return new Response(null, { status: 204 });
      },
    });
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: "Philip's PIN" }));
    const dialog = await screen.findByRole('dialog', { name: "Philip's PIN" });

    await userEvent.type(within(dialog).getByLabelText('PIN'), '12');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save PIN' }));
    expect(await within(dialog).findByText('A PIN is 4 to 8 digits')).toBeInTheDocument();
    expect(sent).toEqual([]);

    await userEvent.type(within(dialog).getByLabelText('PIN'), '34');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save PIN' }));
    expect(await screen.findByRole('row', { name: /Philip.*Has a PIN/ })).toBeInTheDocument();
    expect(sent).toEqual([{ pin: '1234' }]);
  });

  it('removes a PIN after asking', async () => {
    const calls: string[] = [];
    stubApi({
      'GET /api/v1/people/details': () => json({ people: [{ ...PHILIP, hasPin: true }] }),
      'DELETE /api/v1/people/3/pin': () => {
        calls.push('removed');
        return new Response(null, { status: 204 });
      },
    });
    renderPage();
    await userEvent.click(await screen.findByRole('button', { name: "Philip's PIN" }));
    await userEvent.click(await screen.findByRole('button', { name: 'Remove PIN' }));
    const confirm = await screen.findByRole('dialog', { name: "Remove Philip's PIN?" });
    expect(calls).toEqual([]);
    await userEvent.click(within(confirm).getByRole('button', { name: 'Remove PIN' }));
    await screen.findByRole('row', { name: /Philip/ });
    expect(calls).toEqual(['removed']);
  });

  it('deletes a person after asking, and shows why when the server refuses', async () => {
    stubApi({
      'GET /api/v1/people/details': () => json({ people: family() }),
      'DELETE /api/v1/people/3': () =>
        refusal(409, 'Conflict', 'Something still belongs to them. Set them inactive instead.'),
    });
    renderPage();
    const philip = await screen.findByRole('row', { name: /Philip/ });
    await userEvent.click(within(philip).getByRole('button', { name: 'Delete' }));
    const confirm = await screen.findByRole('dialog', { name: 'Delete Philip?' });
    await userEvent.click(within(confirm).getByRole('button', { name: 'Delete' }));

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Could not delete Philip');
    expect(alert).toHaveTextContent('Something still belongs to them. Set them inactive instead.');
    expect(screen.getByRole('row', { name: /Philip/ })).toBeInTheDocument();
  });
});
