import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { resetTimers, timerActions } from '@/shared/sounds';
import { renderUi } from '@/test/renderUi';
import { TimerPreview, TimerTile } from './TimerTile';

const draw = () => renderUi(<TimerTile />);

beforeEach(() => {
  localStorage.clear();
});

describe('TimerTile', () => {
  it('offers the six times with their labels and a way to set your own', () => {
    draw();
    for (const [m, what] of [
      ['1', 'Quick one'],
      ['5', 'Tea'],
      ['10', 'Eggs'],
      ['15', 'Pasta'],
      ['30', 'Homework'],
      ['45', 'Screen time'],
    ]) {
      expect(screen.getByRole('button', { name: `${m} minutes, ${what}` })).toBeVisible();
    }
    expect(screen.getByRole('button', { name: 'Set your own time' })).toBeVisible();
  });

  it('starts timers, stacks them, and each can pause, add a minute and cancel', async () => {
    draw();
    await userEvent.click(screen.getByRole('button', { name: '15 minutes, Pasta' }));
    const pasta = screen.getByRole('group', { name: 'Timer Pasta' });
    expect(within(pasta).getByText('15:00')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Add a timer' }));
    await userEvent.click(screen.getByRole('button', { name: '5 minutes, Tea' }));
    expect(screen.getByRole('group', { name: 'Timer Tea' })).toBeVisible();
    expect(screen.getByText('2 running')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Add a minute to Tea' }));
    expect(
      within(screen.getByRole('group', { name: 'Timer Tea' })).getByText('6:00'),
    ).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Pause Tea' }));
    expect(screen.getByRole('button', { name: 'Resume Tea' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Cancel Pasta' }));
    expect(screen.queryByRole('group', { name: 'Timer Pasta' })).toBeNull();
  });

  it('sets your own time', async () => {
    draw();
    await userEvent.click(screen.getByRole('button', { name: 'Set your own time' }));
    const input = await screen.findByRole('textbox', { name: 'Minutes' });
    await userEvent.clear(input);
    await userEvent.type(input, '12');
    await userEvent.click(screen.getByRole('button', { name: 'Start' }));
    expect(await screen.findByRole('group', { name: 'Timer 12 min' })).toBeVisible();
  });

  it('keeps a running timer across a reload', () => {
    timerActions.start('Eggs', 10);
    resetTimers();
    draw();
    expect(screen.getByRole('group', { name: 'Timer Eggs' })).toBeVisible();
  });

  it('rings: a dark Stop alarm view, and Stop alarm clears it', async () => {
    timerActions.start('Pasta', 1, 0);
    draw();
    expect(screen.getByText('Pasta is done')).toBeVisible();
    expect(screen.getByText('0:00')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Stop alarm' }));
    expect(screen.queryByText('Pasta is done')).toBeNull();
    expect(screen.getByRole('button', { name: 'Set your own time' })).toBeVisible();
  });

  it('the gallery draws the buttons to start one', () => {
    renderUi(<TimerPreview />);
    expect(screen.getByRole('button', { name: 'Set your own time' })).toBeVisible();
    expect(screen.getAllByRole('button').length).toBeGreaterThan(1);
  });
});
