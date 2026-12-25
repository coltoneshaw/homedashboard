import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DinnerBlock } from '../meals/DinnerBlock';
import { FacePicker } from '../people/FacePicker';
import { samplePeople } from '../fixtures/peopleFixtures';
import { MOST_SAID, ReadingContext } from '../base/readingContext';
import { TaskListBlock } from './TaskListBlock';
import { taskSays } from './taskSays';

describe('Read to me on the job rows', () => {
  it.each([
    {
      task: { title: 'Take out the bins', stars: 2, isDone: false },
      says: 'Take out the bins. 2 stars. Not done yet.',
    },
    {
      task: { title: 'Wash the car', stars: 1, isDone: false },
      says: 'Wash the car. 1 star. Not done yet.',
    },
    { task: { title: 'Wipe the door', isDone: true }, says: 'Wipe the door. Done.' },
  ])('says one short sentence: $says', ({ task, says }) => {
    expect(taskSays(task)).toBe(says);
    expect(says.length).toBeLessThanOrEqual(MOST_SAID);
  });

  it('puts a speaker on each up-for-grabs row and reads that sentence', async () => {
    const read = vi.fn();
    renderUi(
      <ReadingContext value={{ isOn: true, current: undefined, read }}>
        <TaskListBlock
          kind="grabs"
          tasks={[{ id: 'bins', title: 'Take out the bins', stars: 2, isDone: false }]}
          onToggle={vi.fn()}
        />
      </ReadingContext>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Read aloud: Take out the bins' }));
    expect(read).toHaveBeenCalledExactlyOnceWith('Take out the bins. 2 stars. Not done yet.');
  });
});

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

  it.each([
    { kind: 'grabs', label: 'Up for grabs', hint: undefined },
    { kind: 'get-ahead', label: 'Get ahead', hint: 'For the days ahead' },
  ] as const)('labels $kind with its hint: $hint', ({ kind, label, hint }) => {
    renderUi(<TaskListBlock kind={kind} tasks={[]} onToggle={vi.fn()} />);
    expect(screen.getByText(label)).toBeVisible();
    if (hint !== undefined) expect(screen.getByText(hint)).toBeVisible();
    expect(screen.queryByText('Anyone')).toBeNull();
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
    await userEvent.click(screen.getByRole('button', { name: /Jo/ }));
    expect(onPick).toHaveBeenCalledWith(samplePeople[1].id);
  });
});
