import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NoteTag } from './NoteTag';

describe('NoteTag', () => {
  it('shows its text', () => {
    renderUi(<NoteTag text="30 minutes" />);
    expect(screen.getByText('30 minutes')).toBeInTheDocument();
  });

  it('looks different when it needs attention', () => {
    renderUi(
      <>
        <NoteTag text="30 minutes" />
        <NoteTag text="Start by 9" attention />
      </>,
    );
    expect(screen.getByText('Start by 9').className).not.toBe(
      screen.getByText('30 minutes').className,
    );
  });
});
