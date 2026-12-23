import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse } from '@/test/stubApi';
import { renderUi, stubApi } from '@/test/renderUi';
import { GoalSheetView } from './GoalSheetView';

const sheet = (subject: string | undefined) => (
  <GoalSheetView subject={subject} onClose={vi.fn()} />
);

describe('GoalSheetView', () => {
  it('shows a goal from its series with what was logged', async () => {
    stubApi(goalsStubs());
    renderUi(sheet('1'));
    expect(await screen.findByText('What has happened')).toBeVisible();
    expect(screen.getByText('Read twelve books')).toBeVisible();
    expect(screen.getByText('About this goal')).toBeVisible();
  });

  it('keeps Close and the way to log in the sheet, whatever the width', async () => {
    stubApi(goalsStubs());
    renderUi(sheet('1'));
    await screen.findByText('What has happened');
    expect(screen.getByRole('heading', { level: 1, name: 'Read twelve books' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Close' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Log' })).toBeVisible();
  });

  it('has no remove, since a goal is closed, never deleted', async () => {
    stubApi(goalsStubs());
    renderUi(sheet('1'));
    await screen.findByText('About this goal');
    expect(screen.queryByRole('button', { name: 'Remove' })).not.toBeInTheDocument();
  });

  it('says so when the goal cannot be loaded', async () => {
    stubApi({ ...goalsStubs(), 'GET /goal-series/{id}': () => refuse(500, 'Down') });
    renderUi(sheet('1'));
    expect(await screen.findByText('Could not load the goal')).toBeVisible();
  });

  it('says there is no such goal for a subject that is not a series', () => {
    stubApi(goalsStubs());
    renderUi(sheet('sample-goal'));
    expect(screen.getByText('No such goal')).toBeVisible();
  });

  it('stays closed with no subject', () => {
    stubApi(goalsStubs());
    renderUi(sheet(undefined));
    expect(screen.queryByText('About this goal')).not.toBeInTheDocument();
  });
});
