import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { VacuumCard } from './VacuumCard';
import type { VacuumAction, VacuumState } from './VacuumCard';

function draw(state: VacuumState, onRun: (action: VacuumAction) => void = () => undefined) {
  return renderUi(
    <VacuumCard
      vacuum={{ id: 'v', name: 'Robot vacuum', state, batteryPercent: 80, needsPin: false }}
      isBusy={false}
      onRun={onRun}
    />,
  );
}

describe('VacuumCard', () => {
  it.each<[VacuumState, string, string[]]>([
    ['docked', 'Docked', ['Start']],
    ['cleaning', 'Cleaning', ['Pause', 'Send home']],
    ['paused', 'Paused', ['Start', 'Send home']],
    ['returning', 'Going home', ['Start']],
    ['error', 'Stuck', ['Start', 'Send home']],
    ['unreachable', 'Not reachable', []],
  ])('says %s as "%s" and enables only %j', (state, words, enabled) => {
    draw(state);
    expect(screen.getByText(words)).toBeInTheDocument();
    for (const name of ['Start', 'Pause', 'Send home']) {
      const button = screen.getByRole('button', { name });
      if (enabled.includes(name)) expect(button).toBeEnabled();
      else expect(button).toBeDisabled();
    }
  });

  it('shows the battery, and says when a stuck vacuum needs a look', () => {
    draw('error');
    expect(screen.getByText('Battery 80%')).toBeInTheDocument();
    expect(screen.getByText('Needs a look')).toBeInTheDocument();
  });

  it.each<[VacuumState, string, VacuumAction]>([
    ['docked', 'Start', 'start'],
    ['cleaning', 'Pause', 'pause'],
    ['cleaning', 'Send home', 'home'],
  ])('asks for %s then "%s" as %s', async (state, name, action) => {
    const onRun = vi.fn();
    draw(state, onRun);
    await userEvent.click(screen.getByRole('button', { name }));
    expect(onRun).toHaveBeenCalledWith(action);
  });
});
