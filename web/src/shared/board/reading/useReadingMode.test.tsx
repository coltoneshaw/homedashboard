import { act, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Link } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { qk } from '@/lib/queryKeys';
import { ReadWords, ReadingContext } from '@/shared/ds';
import { renderUi } from '@/test/renderUi';
import { stubApi } from '@/test/stubApi';
import { connectionState, session } from '@/test/wireFixtures';
import { resetIdle, setIdle } from '../idle/idleState';
import { SpeakerContext } from './speakerContext';
import { BUSY_WAIT_MS } from './speech';
import type { Speaker, SpeechEnd, SpeechOutcome } from './speech';
import { useReadingMode } from './useReadingMode';

/**
A speaker that writes down what it was asked to say, and ends it as the test says.
*/
function fakeSpeaker(
  outcome?: SpeechOutcome,
  detail?: SpeechEnd | ((sentence: string) => SpeechEnd),
) {
  const said: string[] = [];
  let stops = 0;
  const speaker: Speaker = {
    speak: (sentence, onEnd) => {
      said.push(sentence);
      if (outcome) onEnd(outcome, typeof detail === 'function' ? detail(sentence) : detail);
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
      <ReadWords says="Two jobs left today." name="Chores">
        Two jobs left
      </ReadWords>
      <ReadWords says="Pasta for dinner." name="Dinner">
        Pasta
      </ReadWords>
      <Link to="/elsewhere">Go</Link>
      <Link to="/?sheet=log">Sheet</Link>
    </ReadingContext>
  );
}

/**
The server's answer for speech: its connections as any enrolled screen reads them. A module that is
switched off has no connection in the list.
*/
function serve({
  state = 'connected',
  isOn = true,
  who,
}: { state?: 'connected' | 'needs_setup'; isOn?: boolean; who?: number } = {}) {
  stubApi({
    'GET /integrations/states': () => ({
      states: isOn
        ? [connectionState({ key: 'speech', name: 'Speech', state, sample: false })]
        : [],
    }),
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
    { what: 'the module is off (no speech in the list)', set: { isOn: false } },
  ])('has no Read in the dock when $what', async ({ set }) => {
    serve(set);
    draw(fakeSpeaker().speaker);
    await screen.findByRole('link', { name: 'Go' });
    await new Promise((done) => setTimeout(done, 50));
    expect(screen.queryByRole('button', { name: 'Read to me' })).not.toBeInTheDocument();
  });

  it.each([
    { who: 'the bare wall', session: {} },
    { who: "a kid's screen", session: { kind: 'pin' as const, personId: 3, role: 'kid' as const } },
    {
      who: "a parent's screen",
      session: { kind: 'pin' as const, personId: 1, role: 'parent' as const },
    },
  ])(
    'has Read on $who, from the connections any enrolled screen may read',
    async ({ session: here }) => {
      const asked: string[] = [];
      stubApi({
        'GET /integrations/states': () => {
          asked.push('states');
          return {
            states: [
              connectionState({ key: 'speech', name: 'Speech', state: 'connected', sample: false }),
            ],
          };
        },
        'GET /session': () => session(here),
      });
      draw(fakeSpeaker().speaker);
      expect(await readButton()).toBeInTheDocument();
      // Only the list any reader may have: the parents-only list would be refused on a kid's screen.
      expect(asked).toContain('states');
    },
  );

  it('has Read in the dock when the speech connection is connected', async () => {
    serve();
    draw(fakeSpeaker().speaker);
    expect(await readButton()).toBeInTheDocument();
  });

  it('shows no speaker until Read is pressed, then one for each thing, and none after', async () => {
    serve();
    draw(fakeSpeaker().speaker);
    await readButton();
    expect(
      screen.queryByRole('button', { name: /^Read aloud: (Chores|Dinner)/ }),
    ).not.toBeInTheDocument();
    await userEvent.click(await readButton());
    expect(screen.getByRole('button', { name: 'Read aloud: Chores' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Read aloud: Dinner' })).toBeInTheDocument();
    await userEvent.click(await readButton());
    expect(screen.queryByRole('button', { name: 'Read aloud: Chores' })).not.toBeInTheDocument();
  });

  it('says nothing on Read, one sentence on a press, and stops the first for the next', async () => {
    const { speaker, said, stops } = fakeSpeaker();
    serve();
    draw(speaker);
    await userEvent.click(await readButton());
    expect(said).toEqual([]);
    await userEvent.click(screen.getByRole('button', { name: 'Read aloud: Chores' }));
    const before = stops();
    await userEvent.click(screen.getByRole('button', { name: 'Read aloud: Dinner' }));
    expect(said).toEqual(['Two jobs left today.', 'Pasta for dinner.']);
    expect(stops()).toBeGreaterThan(before);
  });

  it.each([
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
    await userEvent.click(screen.getByRole('button', { name: 'Read aloud: Chores' }));
    const before = stops();
    await end();
    expect(said).toEqual(['Two jobs left today.']);
    expect(stops()).toBeGreaterThan(before);
    expect(screen.queryByRole('button', { name: 'Read aloud: Chores' })).not.toBeInTheDocument();
    expect(await readButton()).toHaveAttribute('aria-pressed', 'false');
  });

  it.each([
    {
      what: 'the page changes',
      go: () => userEvent.click(screen.getByRole('link', { name: 'Go' })),
    },
    {
      what: 'a sheet opens',
      go: () => userEvent.click(screen.getByRole('link', { name: 'Sheet' })),
    },
  ])('stays on, with the underlines, when $what, until Read is pressed again', async ({ go }) => {
    const { speaker } = fakeSpeaker();
    serve();
    draw(speaker);
    await userEvent.click(await readButton());
    await go();
    expect(await readButton()).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('button', { name: 'Read aloud: Chores' })).toBeInTheDocument();
    await userEvent.click(await readButton());
    expect(await readButton()).toHaveAttribute('aria-pressed', 'false');
    expect(screen.queryByRole('button', { name: 'Read aloud: Chores' })).not.toBeInTheDocument();
  });

  it('goes off when someone else is here', async () => {
    serve({ who: 1 });
    const { speaker } = fakeSpeaker();
    const { client } = draw(speaker);
    await userEvent.click(await screen.findByRole('button', { name: 'Read to me' }));
    expect(screen.getByRole('button', { name: 'Read aloud: Chores' })).toBeInTheDocument();
    act(() => {
      client.setQueryData(qk.session.all(), session({ kind: 'pin', personId: 2, role: 'kid' }));
    });
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Read aloud: Chores' })).not.toBeInTheDocument();
    });
  });

  it("stops the icon on a refusal and says the server's words at that speaker, not in an alert", async () => {
    const { speaker, said } = fakeSpeaker('refused', { words: 'The voice is not answering.' });
    serve();
    draw(speaker);
    await userEvent.click(await readButton());
    await userEvent.click(screen.getByRole('button', { name: 'Read aloud: Chores' }));
    expect(said).toEqual(['Two jobs left today.']);
    expect(screen.getByRole('button', { name: 'Read aloud: Chores' })).toHaveAttribute(
      'aria-pressed',
      'false',
    );
    // Heard by a screen reader as a status, seen as a quiet label; never an alert or a dialog.
    expect(screen.getByRole('status')).toHaveTextContent('The voice is not answering.');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Read aloud: Chores' })).not.toHaveAttribute(
      'aria-disabled',
    );
    // Only the speaker that was tapped says it.
    expect(screen.getAllByRole('status')).toHaveLength(1);
  });

  it.each([
    {
      what: 'the next tap',
      go: async () => userEvent.click(screen.getByRole('button', { name: 'Read aloud: Dinner' })),
    },
    {
      what: 'the page changing',
      go: async () => userEvent.click(screen.getByRole('link', { name: 'Go' })),
    },
    {
      what: 'Read being turned off',
      go: async () => userEvent.click(screen.getByRole('button', { name: 'Read to me' })),
    },
  ])('takes the words away on $what', async ({ go }) => {
    const { speaker } = fakeSpeaker('refused', (sentence) => ({ words: `No: ${sentence}` }));
    serve();
    draw(speaker);
    await userEvent.click(await readButton());
    await userEvent.click(screen.getByRole('button', { name: 'Read aloud: Chores' }));
    expect(screen.getByRole('status')).toHaveTextContent('No: Two jobs left today.');
    await go();
    expect(screen.queryByText('No: Two jobs left today.')).not.toBeInTheDocument();
  });

  it.each([
    { what: 'a minute when the server did not say how long', wait: undefined, ms: BUSY_WAIT_MS },
    { what: 'as long as the server said', wait: 20, ms: 20_000 },
  ])('does not ask again for $what', async ({ wait, ms }) => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const { speaker, said } = fakeSpeaker('busy', wait === undefined ? {} : { waitSeconds: wait });
    serve();
    draw(speaker);
    const user = userEvent.setup({ advanceTimers: (step) => vi.advanceTimersByTime(step) });
    await user.click(await readButton());
    await user.click(screen.getByRole('button', { name: 'Read aloud: Chores' }));
    expect(screen.getByRole('button', { name: 'Read aloud: Chores' })).toHaveAttribute(
      'aria-disabled',
      'true',
    );
    act(() => {
      vi.advanceTimersByTime(ms - 1000);
    });
    expect(screen.getByRole('button', { name: 'Read aloud: Chores' })).toHaveAttribute(
      'aria-disabled',
      'true',
    );
    act(() => {
      vi.advanceTimersByTime(2000);
    });
    expect(screen.getByRole('button', { name: 'Read aloud: Chores' })).not.toHaveAttribute(
      'aria-disabled',
    );
    expect(said).toEqual(['Two jobs left today.']);
  });
});
