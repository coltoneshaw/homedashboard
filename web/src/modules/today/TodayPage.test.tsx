import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { resetBoards } from '@/shared/board';
import { renderUi, stubApi } from '@/test/renderUi';
import { calendarEvent, personList } from '@/test/wireFixtures';
import { TodayPage } from './TodayPage';

describe('TodayPage', () => {
  beforeEach(() => {
    resetBoards();
  });

  it('shows the day, dinner, each person and the days ahead', async () => {
    // The calendar's tiles are real: the rest of Today is still a draft.
    stubApi({
      'GET /calendar/events': () => ({
        events: [
          calendarEvent({
            title: 'Colton away',
            isAllDay: true,
            isFamily: false,
            personIds: [1],
            start: '2026-12-16T06:00:00Z',
            end: '2026-12-18T06:00:00Z',
            timeLabel: 'All day',
          }),
        ],
      }),
      'GET /people': () => personList(),
    });
    renderUi(<TodayPage />, { route: '/today' });
    expect(await screen.findByText('Colton away')).toBeVisible();
    expect(screen.getByRole('heading', { name: '10:05' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Chicken fajitas' })).toBeVisible();
    expect(screen.getByText('Dinners this week')).toBeVisible();
    expect(screen.queryByText('Start by 9 am')).not.toBeInTheDocument();
    expect(screen.getByText("Everyone's day")).toBeVisible();
    expect(screen.getAllByText('2 left').length).toBeGreaterThan(0);
  });

  it('asks who did an up-for-grabs job and gives them the credit', async () => {
    renderUi(<TodayPage />, { route: '/today' });
    await userEvent.click(screen.getByRole('checkbox', { name: /Take out the bins/ }));
    const dialog = await screen.findByRole('dialog', { name: 'Who did it?' });
    await userEvent.click(within(dialog).getByRole('button', { name: /Winston/ }));
    expect(await screen.findByText('Winston did it')).toBeVisible();
    expect(screen.getByRole('checkbox', { name: /Take out the bins/ })).toBeChecked();
  });

  it("opens tonight's dinner full screen from the Recipe button", async () => {
    renderUi(<TodayPage />, { route: '/today' });
    await userEvent.click(screen.getByRole('button', { name: 'Recipe' }));
    const sheet = await screen.findByRole('dialog');
    expect(within(sheet).getByText('How to make it')).toBeVisible();
    expect(within(sheet).getByText('Start the rice.')).toBeVisible();
  });

  it('says how many more a person has, and opens the whole list from the name', async () => {
    stubApi({ 'GET /people': () => personList() });
    renderUi(<TodayPage />, { route: '/today' });
    const left = await screen.findAllByText('4 left · 2 more inside');
    expect(left.length).toBeGreaterThan(0);
    expect(screen.queryByText('Pack my school bag')).not.toBeInTheDocument();
    const opens = await screen.findAllByRole('button', { name: "Open Winston's list" });
    const [first] = opens;
    if (!first) throw new Error('no Winston card');
    await userEvent.click(first);
    const dialog = await screen.findByRole('dialog', { name: 'Everything for Winston today' });
    expect(within(dialog).getByRole('checkbox', { name: 'Pack my school bag' })).toBeVisible();
  });

  it('plans a dinner for a day that has none', async () => {
    renderUi(<TodayPage />, { route: '/today' });
    await userEvent.click(screen.getByRole('button', { name: 'Plan a dinner for Sun' }));
    const picker = await screen.findByRole('dialog', { name: 'Pick a dinner for Sun' });
    await userEvent.click(within(picker).getByRole('button', { name: /Chili/ }));
    expect(screen.getByText('Chili')).toBeVisible();
    expect(screen.queryByText('Not planned yet')).not.toBeInTheDocument();
  });

  it('opens the calendar full screen from the schedule tile', async () => {
    renderUi(<TodayPage />, { route: '/today' });
    await userEvent.click(screen.getByRole('button', { name: "Open Everyone's day full screen" }));
    const sheet = await screen.findByRole('dialog', { name: /Calendar/ });
    expect(within(sheet).getByText('This month')).toBeVisible();
  });

  it('offers the wall no tile that is for the parents alone', async () => {
    renderUi(<TodayPage />, { route: '/today' });
    await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
    await userEvent.click(screen.getByRole('button', { name: 'Add a tile' }));
    expect(
      await screen.findByRole('button', { name: 'Put Lights on this page' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Monthly check-in/ })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Waiting for a yes/ })).not.toBeInTheDocument();
  });

  it('makes a person card for each person the household has, and no others', async () => {
    const list = personList();
    const kept = { people: list.people.slice(0, 2) };
    stubApi({ 'GET /people': () => kept });
    renderUi(<TodayPage />, { route: '/today' });
    expect(await screen.findAllByRole('button', { name: /^Open .+'s list$/ })).toHaveLength(2);
    expect(screen.queryByRole('button', { name: "Open Winston's list" })).not.toBeInTheDocument();
  });

  it('shows no person cards for an empty household', async () => {
    stubApi({ 'GET /people': () => personList({ people: [] }) });
    renderUi(<TodayPage />, { route: '/today' });
    expect(await screen.findByRole('heading', { name: 'Chicken fajitas' })).toBeVisible();
    expect(screen.queryByRole('button', { name: /^Open .+'s list$/ })).not.toBeInTheDocument();
  });
});
