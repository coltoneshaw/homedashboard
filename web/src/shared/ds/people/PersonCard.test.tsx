import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { samplePeople } from '../fixtures/peopleFixtures';
import { PersonCard } from './PersonCard';

const fi = samplePeople[2];

describe('PersonCard', () => {
  it('counts what is left and ticks a job', async () => {
    const onToggle = vi.fn();
    renderUi(
      <PersonCard
        name={fi.name}
        color={fi.color}
        todos={[
          { id: 'bed', title: 'Make my bed', isDone: true },
          { id: 'dogs', title: 'Feed the dogs', isDone: false },
        ]}
        onToggle={onToggle}
        goal="Read 20 books · 12 done"
      />,
    );
    expect(screen.getByText('1 of 2 left')).toBeVisible();
    expect(screen.getByText('Read 20 books · 12 done')).toBeVisible();
    await userEvent.click(screen.getByRole('checkbox', { name: 'Feed the dogs' }));
    expect(onToggle).toHaveBeenCalledWith('dogs', true);
  });

  it('says so when everything is done', () => {
    renderUi(
      <PersonCard
        name={fi.name}
        color={fi.color}
        todos={[{ id: 'bed', title: 'Make my bed', isDone: true }]}
        onToggle={vi.fn()}
      />,
    );
    expect(screen.getByText('All done')).toBeVisible();
  });

  it.each([
    {
      how: 'a tap',
      open: () => userEvent.click(screen.getByRole('button', { name: "Open Fi's page" })),
    },
    {
      how: 'the keyboard',
      open: async () => {
        await userEvent.tab();
        await userEvent.keyboard('{Enter}');
      },
    },
  ])('opens their page from the face and name by $how', async ({ open }) => {
    const onOpenPage = vi.fn();
    const onOpen = vi.fn();
    renderUi(
      <PersonCard
        name={fi.name}
        color={fi.color}
        todos={[{ id: 'dogs', title: 'Feed the dogs', isDone: false }]}
        onToggle={vi.fn()}
        onOpen={onOpen}
        onOpenPage={onOpenPage}
      />,
    );
    await open();
    expect(onOpenPage).toHaveBeenCalledTimes(1);
    // The whole list is for "+N more" alone.
    expect(onOpen).not.toHaveBeenCalled();
  });
});
