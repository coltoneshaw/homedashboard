import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { peopleContact, peopleDate, peopleNextDate } from '@/test/wireFixtures';
import { renderModule } from '@/test/renderModule';
import { contactsModule } from './module';

const rose = peopleContact({
  id: 1,
  name: 'Grandma Rose',
  who: "Jo's mother",
  likes: 'Lemon cake, black tea',
  allergies: 'nuts',
  dates: [
    peopleDate({ id: 1, kind: 'birthday', month: 1, day: 3, year: 1950 }),
    peopleDate({ id: 2, kind: 'anniversary', month: 6, day: 12, year: 1972 }),
  ],
  next: peopleNextDate({ dateId: 1, date: '2027-01-03', daysAway: 1, years: 77 }),
});

describe('PersonPage', () => {
  it('shows who they are, their next date, food and dates', async () => {
    renderModule(contactsModule, {
      at: '/people/1',
      api: { 'GET /contacts/{id}': () => rose },
    });
    expect(await screen.findByRole('heading', { name: 'Grandma Rose' })).toBeInTheDocument();
    expect(screen.getByText("Jo's mother")).toBeInTheDocument();
    expect(screen.getByText('Birthday tomorrow, turns 77')).toBeInTheDocument();
    expect(screen.getByText('Likes Lemon cake, black tea')).toBeInTheDocument();
    expect(screen.getByText('Allergic to nuts')).toBeInTheDocument();
    expect(screen.getByText('Anniversary')).toBeInTheDocument();
  });

  it('shows no Details row when the server sent none', async () => {
    renderModule(contactsModule, {
      at: '/people/1',
      who: 'kid',
      api: { 'GET /contacts/{id}': () => rose },
    });
    await screen.findByRole('heading', { name: 'Grandma Rose' });
    expect(screen.queryByRole('button', { name: /Details/ })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Edit' })).not.toBeInTheDocument();
  });

  it('shows the private part to a parent and saves a change', async () => {
    const sent: unknown[] = [];
    const withDetails = { ...rose, details: { phone: '555-0100', notes: 'Call after 10' } };
    renderModule(contactsModule, {
      at: '/people/1',
      who: 'parent',
      api: {
        'GET /contacts/{id}': () => withDetails,
        'PUT /contacts/{id}/details': ({ body }) => {
          sent.push(body);
          return withDetails;
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: /Details/ }));
    const box = within(await screen.findByRole('dialog'));
    expect(box.getByText('555-0100')).toBeInTheDocument();
    expect(box.getAllByText('Not set')).toHaveLength(2);
    await userEvent.click(box.getByRole('button', { name: 'Edit details' }));
    await userEvent.type(box.getByLabelText('Email'), 'rose@example.com');
    await userEvent.click(box.getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(sent).toEqual([
        { phone: '555-0100', email: 'rose@example.com', address: '', notes: 'Call after 10' },
      ]);
    });
  });
});
