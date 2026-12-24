import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { choreItem } from '@/test/wireFixtures';
import { JobRow } from './JobRow';

describe('a job row and who may change it', () => {
  it.each([
    {
      what: 'an open job the reader may tick',
      job: { isDone: false },
      note: undefined,
      name: /^Feed the cat(?!,)/,
      isLocked: false,
    },
    {
      what: 'an open sibling job',
      job: { isDone: false },
      note: "Fi's job",
      name: /^Feed the cat, Fi's job/,
      isLocked: true,
    },
    {
      what: 'a done job the reader may take back',
      job: { isDone: true, canUntick: true },
      note: undefined,
      name: /^Feed the cat(?!,)/,
      isLocked: false,
    },
    {
      what: 'a done job the reader may not take back (the screen says no reason)',
      job: { isDone: true, canUntick: false },
      note: undefined,
      name: /^Feed the cat(?!,)/,
      isLocked: true,
    },
    {
      what: 'a done sibling job',
      job: { isDone: true, canUntick: false },
      note: "Fi's job",
      name: /^Feed the cat, Fi's job/,
      isLocked: true,
    },
    {
      what: 'a done job the server lets a reader take back, though the person is not theirs',
      job: { isDone: true, canUntick: true },
      note: "Fi's job",
      name: /^Feed the cat(?!,)/,
      isLocked: false,
    },
  ])('$what: locked is $isLocked', async ({ job, note, name, isLocked }) => {
    const onTick = vi.fn();
    renderUi(<JobRow job={choreItem(job)} onTick={onTick} lockedNote={note} />);
    const row = screen.getByRole('checkbox', { name });
    if (isLocked) expect(row).toHaveAttribute('aria-disabled', 'true');
    else expect(row).not.toHaveAttribute('aria-disabled');
    await userEvent.click(row);
    expect(onTick).toHaveBeenCalledTimes(isLocked ? 0 : 1);
    if (job.isDone) expect(row).toBeChecked();
  });
});
