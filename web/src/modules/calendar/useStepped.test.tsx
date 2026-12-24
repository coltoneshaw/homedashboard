import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Button, Text } from '@/shared/ds';
import { renderUi } from '@/test/renderUi';
import { stubApi } from '@/test/stubApi';
import { session } from '@/test/wireFixtures';
import { useStepped } from './useStepped';

// A test about time: the clock is moved by hand past the screen's 90 idle seconds.

async function wait(seconds: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(seconds * 1000);
  });
}

const user = userEvent.setup({
  advanceTimers: (delay) => {
    vi.advanceTimersByTime(delay);
  },
});

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
});

afterEach(() => {
  vi.useRealTimers();
});

function Stepper() {
  const [steps, setSteps] = useStepped();
  return (
    <>
      <Text>{`Stepped ${String(steps)}`}</Text>
      <Button
        onClick={() => {
          setSteps(steps + 1);
        }}
      >
        Next
      </Button>
    </>
  );
}

describe('useStepped', () => {
  it.each([
    { after: 89, shows: 'Stepped 1' },
    { after: 90, shows: 'Stepped 0' },
  ])('after $after quiet seconds shows $shows', async ({ after, shows }) => {
    stubApi({ 'GET /session': () => session({ idleSeconds: 90 }) });
    renderUi(<Stepper />);
    await wait(1);
    await user.click(screen.getByRole('button', { name: 'Next' }));
    expect(screen.getByText('Stepped 1')).toBeVisible();
    await wait(after);
    expect(screen.getByText(shows)).toBeVisible();
  });
});
