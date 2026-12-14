import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DinnerCard } from './DinnerCard';
import { NoteTag } from './NoteTag';

describe('DinnerCard', () => {
  it('shows the dinner and its tag', () => {
    renderUi(
      <DinnerCard
        title="Slow cooker chili"
        planned
        tag={<NoteTag text="Start by 9" attention />}
      />,
    );
    expect(screen.getByText('Dinner')).toBeInTheDocument();
    expect(screen.getByText('Slow cooker chili')).toBeInTheDocument();
    expect(screen.getByText('Start by 9')).toBeInTheDocument();
  });

  it('says so when nothing is planned', () => {
    renderUi(<DinnerCard title="" planned={false} />);
    expect(screen.getByText('Not planned yet')).toBeInTheDocument();
  });
});
