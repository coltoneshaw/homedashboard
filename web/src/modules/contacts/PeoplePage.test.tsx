import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { peopleContact, peopleDate, peopleNextDate } from '@/test/wireFixtures';
import type { PeopleContact } from '@/lib/wire';
import { renderModule } from '@/test/renderModule';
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
