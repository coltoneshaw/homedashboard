import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { goalViz, vizCell } from '@/test/wireFixtures';
import { GoalVizView } from './GoalVizView';

describe('GoalVizView', () => {
  it('draws boxes for a reach-a-number goal', () => {
    renderUi(
      <GoalVizView
        viz={goalViz({ type: 'boxes', total: 20, filled: 12, cells: [] })}
        size="card"
      />,
    );
    expect(screen.getByRole('img', { name: '12 of 20' })).toBeInTheDocument();
  });

  it('draws a week of days, with the line beside them', () => {
    renderUi(
      <GoalVizView
        viz={goalViz({ text: 'Next run Wednesday' })}
        size="card"
        personColor="#9ec9ff"
      />,
    );
    expect(screen.getByRole('img', { name: 'Monday, done' })).toBeInTheDocument();
    expect(screen.getByText('Next run Wednesday')).toBeInTheDocument();
  });

  it('draws a year of months', () => {
    const cells = [vizCell({ label: 'J', state: 'yes' }), vizCell({ label: 'F', state: 'now' })];
    renderUi(<GoalVizView viz={goalViz({ type: 'months', cells })} size="card" />);
    expect(screen.getByRole('img', { name: '1 of 2 months' })).toBeInTheDocument();
  });

  it('draws a ladder, labelled when big', () => {
    const cells = [
      vizCell({ label: 'W1', state: 'done', height: 40 }),
      vizCell({ label: 'W2', state: 'current', height: 80 }),
    ];
    renderUi(<GoalVizView viz={goalViz({ type: 'ladder', cells })} size="big" />);
    expect(screen.getByRole('img', { name: '1 of 2 steps done' })).toHaveTextContent('W1W2');
  });

  it('draws a countdown', () => {
    renderUi(
      <GoalVizView
        viz={goalViz({ type: 'countdown', value: '11', unit: 'sleeps', text: 'Christmas morning' })}
        size="card"
      />,
    );
    expect(screen.getByText('11')).toBeInTheDocument();
    expect(screen.getByText('sleeps')).toBeInTheDocument();
    expect(screen.getByText('Christmas morning')).toBeInTheDocument();
  });

  it('falls back to words', () => {
    renderUi(<GoalVizView viz={goalViz({ type: 'text', text: 'Decided: yes' })} size="big" />);
    expect(screen.getByText('Decided: yes')).toBeInTheDocument();
  });
});
