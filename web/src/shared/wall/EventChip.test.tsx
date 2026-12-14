import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { EventChip } from './EventChip';

describe('EventChip', () => {
  it("shows the event and its time on the person's colour", () => {
    renderUi(
      <EventChip
        title="Swim lesson"
        timeLabel="4:00 to 5:00"
        variant="person"
        personColor="#9be7b8"
      />,
    );
    const title = screen.getByText('Swim lesson');
    expect(screen.getByText('4:00 to 5:00')).toBeInTheDocument();
    expect(title.parentElement?.style.getPropertyValue('--person')).toBe('#9be7b8');
  });

  it.each(['background', 'shared'] as const)('shows a %s event without a time', (variant) => {
    renderUi(<EventChip title="School" variant={variant} />);
    expect(screen.getByText('School').parentElement?.childElementCount).toBe(1);
  });
});
