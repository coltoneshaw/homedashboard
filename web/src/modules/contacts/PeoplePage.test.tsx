import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { peopleContact, peopleDate, peopleNextDate } from '@/test/wireFixtures';
import type { PeopleContact } from '@/lib/wire';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/renderUi';
import { contactsModule } from './module';

const rose = peopleContact({
  id: 1,
  name: 'Grandma Rose',
  who: 'Grandma',
  dates: [
    peopleDate({ id: 1, kind: 'birthday', month: 1, day: 3, year: 1950 }),
    peopleDate({ id: 2, kind: 'anniversary', month: 6, day: 12, year: 1972 }),
  ],
  next: peopleNextDate({ dateId: 1, date: '2027-01-03', daysAway: 1, years: 77 }),
});

const sam = peopleContact({
  id: 2,
  name: 'Uncle Sam',
  who: 'Uncle',
  isParentsOnly: true,
  dates: [peopleDate({ id: 3, month: 1, day: 2 })],
  next: peopleNextDate({ dateId: 3, date: '2027-01-02', daysAway: 0 }),
});

const show = (contacts: PeopleContact[]) =>
  renderModule(contactsModule, {
    at: '/people',
    api: { 'GET /contacts': () => ({ contacts }) },
  });

describe('PeoplePage', () => {
  it('shows each person with the next date in words', async () => {
    show([sam, rose]);
    expect(await screen.findByText('Grandma Rose')).toBeInTheDocument();
    expect(screen.getByText('Birthday tomorrow, turns 77')).toBeInTheDocument();
    expect(screen.getByText('Jan 3')).toBeInTheDocument();
    expect(screen.getByText('Today')).toBeInTheDocument();
    expect(screen.getByText('Jan 2')).toBeInTheDocument();
    expect(screen.getByText('Parents')).toBeInTheDocument();
  });

  it('says so when no one is there yet', async () => {
    show([]);
    expect(await screen.findByText('No people yet')).toBeInTheDocument();
    expect(screen.getAllByRole('button', { name: 'Add person' })).toHaveLength(2);
  });

  it('opens a person with every date and how far off it is', async () => {
    show([rose]);
    await userEvent.click(await screen.findByRole('button', { name: /Grandma Rose/ }));
    expect(await screen.findByText('January 3, 1950')).toBeInTheDocument();
    expect(screen.getByText('June 12, 1972')).toBeInTheDocument();
    const box = within(screen.getByRole('dialog'));
    expect(box.getAllByText(/^(Today|Tomorrow|In \d+ days)$/)).toHaveLength(2);
    expect(box.getByText(/^\d+ years$/)).toBeInTheDocument();
    expect(box.getAllByRole('button', { name: 'Close' })).toHaveLength(2);
    expect(box.getByRole('button', { name: 'Edit' })).toBeInTheDocument();
  });
});

async function openAdd() {
  const buttons = await screen.findAllByRole('button', { name: 'Add person' });
  const [first] = buttons;
  if (first === undefined) throw new Error('no Add person button');
  await userEvent.click(first);
}

describe('PeoplePage changes', () => {
  it('adds a person with a date', async () => {
    const sent: unknown[] = [];
    renderModule(contactsModule, {
      at: '/people',
      api: {
        'GET /contacts': () => ({ contacts: [] }),
        'POST /contacts': ({ body }) => {
          sent.push(body);
          return peopleContact({ id: 9, name: body.name });
        },
      },
    });
    await openAdd();
    const form = within(await screen.findByRole('dialog'));
    await userEvent.type(form.getByLabelText(/Name/), 'Aunt Bea');
    await userEvent.type(form.getByLabelText('Who they are'), 'Aunt');
    await userEvent.click(form.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual([{ name: 'Aunt Bea', who: 'Aunt', isParentsOnly: false, dates: [] }]);
    });
  });

  it('saves an edit as the person, then their dates', async () => {
    const calls: string[] = [];
    renderModule(contactsModule, {
      at: '/people',
      api: {
        'GET /contacts': () => ({ contacts: [rose] }),
        'PATCH /contacts/{id}': ({ body }) => {
          calls.push(`PATCH ${JSON.stringify(body)}`);
          return rose;
        },
        'PUT /contacts/{id}/dates': ({ body }) => {
          calls.push(`PUT ${String(body.dates.length)}`);
          return rose;
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: /Grandma Rose/ }));
    await userEvent.click(await screen.findByRole('button', { name: 'Edit' }));
    const form = within(await screen.findByRole('dialog'));
    await userEvent.clear(form.getByLabelText('Who they are'));
    await userEvent.type(form.getByLabelText('Who they are'), 'Gran');
    await userEvent.click(form.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(calls).toEqual([
        'PATCH {"name":"Grandma Rose","who":"Gran","isParentsOnly":false}',
        'PUT 2',
      ]);
    });
  });

  it('shows why a save was refused', async () => {
    renderModule(contactsModule, {
      at: '/people',
      api: {
        'GET /contacts': () => ({ contacts: [] }),
        'POST /contacts': () => refuse(400, 'Give them a name.'),
      },
    });
    await openAdd();
    const form = within(await screen.findByRole('dialog'));
    await userEvent.type(form.getByLabelText(/Name/), 'x');
    await userEvent.click(form.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Give them a name.')).toBeInTheDocument();
  });

  it.each(['kid'] as const)('gives %s no Add person and no Edit', async (who) => {
    renderModule(contactsModule, {
      at: '/people',
      who,
      api: { 'GET /contacts': () => ({ contacts: [rose] }) },
    });
    await userEvent.click(await screen.findByRole('button', { name: /Grandma Rose/ }));
    expect(await screen.findByRole('dialog')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Edit' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Add person' })).not.toBeInTheDocument();
  });
});
