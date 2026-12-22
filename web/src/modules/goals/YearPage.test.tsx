import { screen } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { resetGoals } from './goalsStore';
import { goalsModule } from './module';

describe('YearPage', () => {
  beforeEach(() => {
    resetGoals();
  });

  it('shows the word, the question and the three parts of life', () => {
    renderModule(goalsModule, { at: '/goals/year' });
    expect(screen.getByRole('heading', { name: 'Intentional' })).toBeVisible();
    expect(
      screen.getByRole('heading', {
        name: 'Does this choice move us toward the kind of family we want to be?',
      }),
    ).toBeVisible();
    expect(screen.getByText('Financial health')).toBeVisible();
    expect(screen.getByText('Physical health')).toBeVisible();
    expect(screen.getByText('Relational health')).toBeVisible();
    expect(screen.getByText('Draft until the retreat')).toBeVisible();
  });

  it('says it is sample content', () => {
    renderModule(goalsModule, { at: '/goals/year' });
    expect(screen.getByText('This is sample content')).toBeVisible();
  });

  it('names the goals under each part and says how the ones in trouble are going', () => {
    renderModule(goalsModule, { at: '/goals/year' });
    expect(screen.getByText('Date night, once a month · Behind')).toBeVisible();
    expect(screen.getByText('Read 20 books')).toBeVisible();
    expect(screen.getByText('1 more behind the parent PIN')).toBeVisible();
    expect(screen.queryByText(/Estate plan/)).not.toBeInTheDocument();
  });

  it('lists the rhythm that keeps it alive and the dates to protect', () => {
    renderModule(goalsModule, { at: '/goals/year' });
    expect(screen.getByText('Weekly reset')).toBeVisible();
    expect(screen.getByText('Next: Dec 20')).toBeVisible();
    expect(screen.getByText('0 of 6 sessions')).toBeVisible();
    expect(screen.getByText('Camping trip')).toBeVisible();
  });
});
