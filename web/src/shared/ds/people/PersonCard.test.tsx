import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { samplePeople } from '../fixtures/peopleFixtures';
import { PersonCard } from './PersonCard';

const philip = samplePeople[2];

describe('PersonCard', () => {
  it('counts what is left and ticks a job', async () => {
    const onToggle = vi.fn();
    renderUi(
      <PersonCard
        name={philip.name}
        color={philip.color}
        todos={[
          { id: 'bed', title: 'Make my bed', isDone: true },
          { id: 'dogs', title: 'Feed the dogs', isDone: false },
        ]}
        onToggle={onToggle}
        goal="Read 20 books · 12 done"
      />,
    );
    expect(screen.getByText('1 left')).toBeVisible();
    expect(screen.getByText('Read 20 books · 12 done')).toBeVisible();
    await userEvent.click(screen.getByRole('checkbox', { name: 'Feed the dogs' }));
    expect(onToggle).toHaveBeenCalledWith('dogs', true);
  });

  it('says so when everything is done', () => {
    renderUi(
      <PersonCard
        name={philip.name}
        color={philip.color}
        todos={[{ id: 'bed', title: 'Make my bed', isDone: true }]}
        onToggle={vi.fn()}
      />,
    );
    expect(screen.getByText('All done')).toBeVisible();
  });
});
