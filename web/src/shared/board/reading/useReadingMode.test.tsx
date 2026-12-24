import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Link } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { qk } from '@/lib/queryKeys';
import { ReadHere, ReadingContext } from '@/shared/ds';
import { renderUi } from '@/test/renderUi';
import { stubApi } from '@/test/stubApi';
import { session } from '@/test/wireFixtures';
import { resetIdle, setIdle } from '../idle/idleState';
import { BUSY_WAIT_MS, SpeechContext } from './speech';
import type { Speaker, SpeechOutcome } from './speech';
import { useReadingMode } from './useReadingMode';

/**
A speaker that writes down what it was asked to say, and ends it as the test says.
*/
function fakeSpeaker(outcome?: SpeechOutcome) {
  const said: string[] = [];
  let stops = 0;
  const speaker: Speaker = {
    speak: (sentence, onEnd) => {
      said.push(sentence);
      if (outcome) onEnd(outcome);
    },
    stop: () => {
      stops += 1;
    },
  };
  return { speaker, said, stops: () => stops };
}

function Screen() {
  const { reading, dock } = useReadingMode();
  return (
    <ReadingContext value={reading}>
      {dock ? (
        <button type="button" aria-pressed={dock.isReading} onClick={dock.onToggleReading}>
          Read to me
        </button>
      ) : null}
      <ReadHere says="Two jobs left today." name="Chores" />
      <ReadHere says="Pasta for dinner." name="Dinner" />
      <Link to="/elsewhere">Go</Link>
      <Link to="/?sheet=log">Sheet</Link>
    </ReadingContext>
  );
}

function draw(speaker: Speaker, isAvailable = true, isServerless = true) {
  return renderUi(
    <SpeechContext value={{ speaker, isAvailable }}>
      <Screen />
    </SpeechContext>,
    { isServerless },
  );
}

afterEach(() => {
  resetIdle();
  vi.useRealTimers();
});

describe('reading mode', () => {
  it('has no Read in the dock until the server says speech works here', () => {
    draw(fakeSpeaker().speaker, false);
    expect(screen.queryByRole('button', { name: 'Read to me' })).not.toBeInTheDocument();
  });

  it('shows no speaker until Read is pressed, then one for each thing, and none after', async () => {
    draw(fakeSpeaker().speaker);
    expect(screen.queryByRole('button', { name: /^Read (Chores|Dinner)/ })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    expect(screen.getByRole('button', { name: 'Read Chores' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Read Dinner' })).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    expect(screen.queryByRole('button', { name: 'Read Chores' })).not.toBeInTheDocument();
  });

  it('says nothing on Read, one sentence on a press, and stops the first for the next', async () => {
    const { speaker, said, stops } = fakeSpeaker();
    draw(speaker);
    await userEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    expect(said).toEqual([]);
    await userEvent.click(screen.getByRole('button', { name: 'Read Chores' }));
    const before = stops();
    await userEvent.click(screen.getByRole('button', { name: 'Read Dinner' }));
    expect(said).toEqual(['Two jobs left today.', 'Pasta for dinner.']);
    expect(stops()).toBeGreaterThan(before);
  });

  it.each([
    {
      what: 'the page changes',
      end: () => userEvent.click(screen.getByRole('link', { name: 'Go' })),
    },
    {
      what: 'a sheet opens',
      end: () => userEvent.click(screen.getByRole('link', { name: 'Sheet' })),
    },
    {
      what: 'the screen goes idle',
      end: () => {
        act(() => {
          setIdle(true);
        });
        return Promise.resolve();
      },
    },
  ])('goes off and stops what is said when $what', async ({ end }) => {
    const { speaker, said, stops } = fakeSpeaker();
    draw(speaker);
    await userEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    await userEvent.click(screen.getByRole('button', { name: 'Read Chores' }));
    const before = stops();
    await end();
    expect(said).toEqual(['Two jobs left today.']);
    expect(stops()).toBeGreaterThan(before);
    expect(screen.queryByRole('button', { name: 'Read Chores' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Read to me' })).toHaveAttribute(
      'aria-pressed',
      'false',
    );
  });

  it('goes off when someone else is here', async () => {
    stubApi({ 'GET /session': () => session({ kind: 'pin', personId: 1, role: 'kid' }) });
    const { speaker } = fakeSpeaker();
    const { client } = draw(speaker, true, false);
    await userEvent.click(await screen.findByRole('button', { name: 'Read to me' }));
    expect(screen.getByRole('button', { name: 'Read Chores' })).toBeInTheDocument();
    act(() => {
      client.setQueryData(qk.session.all(), session({ kind: 'pin', personId: 2, role: 'kid' }));
    });
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Read Chores' })).not.toBeInTheDocument();
    });
  });

  it('stops the icon on a refusal and shows nothing', async () => {
    const { speaker, said } = fakeSpeaker('refused');
    draw(speaker);
    await userEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    await userEvent.click(screen.getByRole('button', { name: 'Read Chores' }));
    expect(said).toEqual(['Two jobs left today.']);
    expect(screen.getByRole('button', { name: 'Read Chores' })).not.toHaveAttribute('aria-pressed');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Read Chores' })).toBeEnabled();
  });

  it('does not ask again for a minute after the server says busy', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const { speaker, said } = fakeSpeaker('busy');
    draw(speaker);
    const user = userEvent.setup({ advanceTimers: (ms) => vi.advanceTimersByTime(ms) });
    await user.click(screen.getByRole('button', { name: 'Read to me' }));
    await user.click(screen.getByRole('button', { name: 'Read Chores' }));
    expect(screen.getByRole('button', { name: 'Read Chores' })).toBeDisabled();
    act(() => {
      vi.advanceTimersByTime(BUSY_WAIT_MS - 1000);
    });
    expect(screen.getByRole('button', { name: 'Read Chores' })).toBeDisabled();
    act(() => {
      vi.advanceTimersByTime(2000);
    });
    expect(screen.getByRole('button', { name: 'Read Chores' })).toBeEnabled();
    expect(said).toEqual(['Two jobs left today.']);
  });
});
