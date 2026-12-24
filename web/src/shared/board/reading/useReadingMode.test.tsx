import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Link } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { qk } from '@/lib/queryKeys';
import type { Module } from '@/lib/wire';
import { ReadHere, ReadingContext } from '@/shared/ds';
import { renderUi } from '@/test/renderUi';
import { stubApi } from '@/test/stubApi';
import { moduleList, session } from '@/test/wireFixtures';
import { resetIdle, setIdle } from '../idle/idleState';
import { SpeakerContext } from './speakerContext';
import { BUSY_WAIT_MS } from './speech';
import type { Speaker, SpeechOutcome } from './speech';
import { useReadingMode } from './useReadingMode';

/**
A speaker that writes down what it was asked to say, and ends it as the test says.
*/
function fakeSpeaker(outcome?: SpeechOutcome, waitSeconds?: number) {
  const said: string[] = [];
  let stops = 0;
  const speaker: Speaker = {
    speak: (sentence, onEnd) => {
      said.push(sentence);
      if (outcome) onEnd(outcome, waitSeconds);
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

const speechModule: Module = {
  id: 'speech',
  name: 'Read to me',
  about: 'Reads things aloud.',
  isEnabled: true,
  isCore: false,
  pages: [],
};

/**
The server's answer for speech: connected and on, or either one not.
*/
function serve({
  state = 'connected',
  isEnabled = true,
  who,
}: { state?: 'connected' | 'needs_setup'; isEnabled?: boolean; who?: number } = {}) {
  stubApi({
    'GET /integrations/states': () => ({
      states: [{ key: 'speech', name: 'Speech', state, sample: false }],
    }),
    'GET /modules': () => moduleList({ modules: [{ ...speechModule, isEnabled }] }),
    'GET /session': () =>
      session(who === undefined ? {} : { kind: 'pin', personId: who, role: 'kid' }),
  });
}

function draw(speaker: Speaker) {
  return renderUi(
    <SpeakerContext value={speaker}>
      <Screen />
    </SpeakerContext>,
    { isServerless: false },
  );
}

const readButton = () => screen.findByRole('button', { name: 'Read to me' });

afterEach(() => {
  resetIdle();
  vi.useRealTimers();
});

describe('reading mode', () => {
  it.each([
    { what: 'the integration is not set up', set: { state: 'needs_setup' as const } },
    { what: 'a parent has the module off', set: { isEnabled: false } },
  ])('has no Read in the dock when $what', async ({ set }) => {
    serve(set);
    draw(fakeSpeaker().speaker);
    await screen.findByRole('link', { name: 'Go' });
    await new Promise((done) => setTimeout(done, 50));
    expect(screen.queryByRole('button', { name: 'Read to me' })).not.toBeInTheDocument();
  });

  it('has Read in the dock when the integration is connected and the module is on', async () => {
    serve();
    draw(fakeSpeaker().speaker);
    expect(await readButton()).toBeInTheDocument();
  });

  it('shows no speaker until Read is pressed, then one for each thing, and none after', async () => {
    serve();
    draw(fakeSpeaker().speaker);
    await readButton();
    expect(screen.queryByRole('button', { name: /^Read (Chores|Dinner)/ })).not.toBeInTheDocument();
    await userEvent.click(await readButton());
    expect(screen.getByRole('button', { name: 'Read Chores' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Read Dinner' })).toBeInTheDocument();
    await userEvent.click(await readButton());
    expect(screen.queryByRole('button', { name: 'Read Chores' })).not.toBeInTheDocument();
  });

  it('says nothing on Read, one sentence on a press, and stops the first for the next', async () => {
    const { speaker, said, stops } = fakeSpeaker();
    serve();
    draw(speaker);
    await userEvent.click(await readButton());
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
    serve();
    draw(speaker);
    await userEvent.click(await readButton());
    await userEvent.click(screen.getByRole('button', { name: 'Read Chores' }));
    const before = stops();
    await end();
    expect(said).toEqual(['Two jobs left today.']);
    expect(stops()).toBeGreaterThan(before);
    expect(screen.queryByRole('button', { name: 'Read Chores' })).not.toBeInTheDocument();
    expect(await readButton()).toHaveAttribute('aria-pressed', 'false');
  });

  it('goes off when someone else is here', async () => {
    serve({ who: 1 });
    const { speaker } = fakeSpeaker();
    const { client } = draw(speaker);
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
    serve();
    draw(speaker);
    await userEvent.click(await readButton());
    await userEvent.click(screen.getByRole('button', { name: 'Read Chores' }));
    expect(said).toEqual(['Two jobs left today.']);
    expect(screen.getByRole('button', { name: 'Read Chores' })).not.toHaveAttribute('aria-pressed');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Read Chores' })).toBeEnabled();
  });

  it.each([
    { what: 'a minute when the server did not say how long', wait: undefined, ms: BUSY_WAIT_MS },
    { what: 'as long as the server said', wait: 20, ms: 20_000 },
  ])('does not ask again for $what', async ({ wait, ms }) => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const { speaker, said } = fakeSpeaker('busy', wait);
    serve();
    draw(speaker);
    const user = userEvent.setup({ advanceTimers: (step) => vi.advanceTimersByTime(step) });
    await user.click(await readButton());
    await user.click(screen.getByRole('button', { name: 'Read Chores' }));
    expect(screen.getByRole('button', { name: 'Read Chores' })).toBeDisabled();
    act(() => {
      vi.advanceTimersByTime(ms - 1000);
    });
    expect(screen.getByRole('button', { name: 'Read Chores' })).toBeDisabled();
    act(() => {
      vi.advanceTimersByTime(2000);
    });
    expect(screen.getByRole('button', { name: 'Read Chores' })).toBeEnabled();
    expect(said).toEqual(['Two jobs left today.']);
  });
});
