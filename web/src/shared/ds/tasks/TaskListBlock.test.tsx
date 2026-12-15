import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DinnerBlock } from '../meals/DinnerBlock';
import { FacePicker } from '../people/FacePicker';
import { samplePeople } from '../fixtures/peopleFixtures';
import { TaskListBlock } from './TaskListBlock';

describe('TaskListBlock', () => {
  it('ticks an up-for-grabs job', async () => {
    const onToggle = vi.fn();
    renderUi(
      <TaskListBlock
        kind="grabs"
        tasks={[{ id: 'bins', title: 'Take out the bins', stars: 2, isDone: false }]}
        onToggle={onToggle}
      />,
    );
    expect(screen.getByText('Up for grabs')).toBeVisible();
    await userEvent.click(screen.getByRole('checkbox', { name: /Take out the bins/ }));
    expect(onToggle).toHaveBeenCalledWith('bins', true);
  });

  it('says when there is nothing', () => {
    renderUi(<TaskListBlock kind="get-ahead" tasks={[]} onToggle={vi.fn()} />);
    expect(screen.getByText('Nothing to get ahead on.')).toBeVisible();
  });
});

describe('DinnerBlock', () => {
  it('offers to pick when nothing is planned', async () => {
    const onPlan = vi.fn();
    renderUi(<DinnerBlock onPlan={onPlan} />);
    expect(screen.getByRole('heading', { name: 'Not planned yet' })).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Pick a dinner' }));
    expect(onPlan).toHaveBeenCalled();
  });
});

describe('FacePicker', () => {
  it('picks a person', async () => {
    const onPick = vi.fn();
    renderUi(<FacePicker people={samplePeople} onPick={onPick} />);
    await userEvent.click(screen.getByRole('button', { name: /Haley/ }));
    expect(onPick).toHaveBeenCalledWith(samplePeople[1].id);
  });
});
