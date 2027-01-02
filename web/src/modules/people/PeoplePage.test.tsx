import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { peopleModule } from './module';

const rose = {
  id: 'p1',
  name: 'Grandma Rose',
  who: 'Grandma',
  isParentsOnly: false,
  dates: [
    { id: 'd1', kind: 'birthday', month: 1, day: 3, year: 1950 },
    { id: 'd2', kind: 'anniversary', month: 6, day: 12, year: 1972 },
  ],
  next: { dateId: 'd1', kind: 'birthday', date: '2027-01-03', daysAway: 1, years: 77 },
} as const;

const sam = {
  id: 'p2',
  name: 'Uncle Sam',
  who: 'Uncle',
  isParentsOnly: true,
  dates: [{ id: 'd3', kind: 'birthday', month: 1, day: 2 }],
  next: { dateId: 'd3', kind: 'birthday', date: '2027-01-02', daysAway: 0 },
} as const;

const show = (contacts: readonly unknown[]) =>
  renderModule(peopleModule, {
    at: '/people',
    api: { 'GET /people/contacts': () => ({ contacts }) },
  });

describe('PeoplePage', () => {
  it('shows each person with the next date in words', async () => {
    show([sam, rose]);
    expect(await screen.findByText('Grandma Rose')).toBeInTheDocument();
    expect(screen.getByText('Tomorrow')).toBeInTheDocument();
    expect(screen.getByText('Birthday · Jan 3 · Turns 77')).toBeInTheDocument();
    expect(screen.getByText('Today')).toBeInTheDocument();
    expect(screen.getByText('Birthday · Jan 2')).toBeInTheDocument();
    expect(screen.getByText('Parents')).toBeInTheDocument();
  });

  it('says so when no one is there yet', async () => {
    show([]);
    expect(await screen.findByText(/No one yet/)).toBeInTheDocument();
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
