import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useEffect } from 'react';
import { describe, expect, it, vi } from 'vitest';
import type { Speaker } from '@/shared/read/speech';
import { renderUi } from '@/test/renderUi';
import { useReadAloud } from './useReadAloud';

function recordingSpeaker(hasVoice = true) {
  const said: string[] = [];
  const speaker: Speaker = {
    available: () => hasVoice,
    speak: (text) => {
      said.push(text);
    },
    cancel: vi.fn(),
  };
  return { speaker, said };
}

interface WallProperties {
  onTick: () => void;
}

/**
Stands in for the idle rules: something outside any tap turning it off.
*/
const IDLE = 'test-idle';

function Wall({ onTick }: WallProperties) {
  const readAloud = useReadAloud();
  const { turnOff } = readAloud;
  useEffect(() => {
    addEventListener(IDLE, turnOff);
    return () => {
      removeEventListener(IDLE, turnOff);
    };
  }, [turnOff]);
  return (
    <>
      <button type="button" data-say="Feed the dogs. For Philip." onClick={onTick}>
        <span>Feed the dogs</span>
      </button>
      <a href="/goals">Our goals</a>
      <p>Dinner tonight: tacos</p>
      <button type="button" data-read-toggle="" onClick={readAloud.toggle}>
        {readAloud.on ? 'Reading' : 'Read to me'}
      </button>
    </>
  );
}

describe('ReadAloudProvider', () => {
  it('lets taps act while it is off', async () => {
    const { speaker, said } = recordingSpeaker();
    const onTick = vi.fn();
    renderUi(<Wall onTick={onTick} />, { speaker });
    await userEvent.click(screen.getByText('Feed the dogs'));
    expect(onTick).toHaveBeenCalledTimes(1);
    expect(said).toEqual([]);
  });

  it('speaks the data-say sentence and does not act while it is on', async () => {
    const { speaker, said } = recordingSpeaker();
    const onTick = vi.fn();
    renderUi(<Wall onTick={onTick} />, { speaker });
    await userEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    said.length = 0;

    await userEvent.click(screen.getByText('Feed the dogs'));
    expect(said).toEqual(['Feed the dogs. For Philip.']);
    expect(onTick).not.toHaveBeenCalled();
  });

  it("speaks an element's own text when there is no better sentence", async () => {
    const { speaker, said } = recordingSpeaker();
    renderUi(<Wall onTick={vi.fn()} />, { speaker });
    await userEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    said.length = 0;

    await userEvent.click(screen.getByText('Dinner tonight: tacos'));
    expect(said).toEqual(['Dinner tonight: tacos']);
  });

  it('reads a link instead of following it', async () => {
    const { speaker, said } = recordingSpeaker();
    renderUi(<Wall onTick={vi.fn()} />, { speaker, route: '/', path: '/' });
    await userEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    said.length = 0;

    await userEvent.click(screen.getByRole('link', { name: 'Our goals' }));
    expect(said).toEqual(['Our goals']);
    expect(screen.queryByText(/Went to/)).not.toBeInTheDocument();
  });

  it('leaves the Read to me button working, and acts again once it is off', async () => {
    const { speaker, said } = recordingSpeaker();
    const onTick = vi.fn();
    renderUi(<Wall onTick={onTick} />, { speaker });
    await userEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    await userEvent.click(screen.getByRole('button', { name: 'Reading' }));
    expect(screen.getByRole('button', { name: 'Read to me' })).toBeInTheDocument();
    expect(speaker.cancel).toHaveBeenCalled();
    said.length = 0;

    await userEvent.click(screen.getByText('Feed the dogs'));
    expect(onTick).toHaveBeenCalledTimes(1);
    expect(said).toEqual([]);
  });

  it('can be turned off from outside, as the idle rules do', async () => {
    const { speaker } = recordingSpeaker();
    const onTick = vi.fn();
    renderUi(<Wall onTick={onTick} />, { speaker });
    await userEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    expect(screen.getByRole('button', { name: 'Reading' })).toBeInTheDocument();

    act(() => {
      dispatchEvent(new Event(IDLE));
    });
    expect(screen.getByRole('button', { name: 'Read to me' })).toBeInTheDocument();
    expect(speaker.cancel).toHaveBeenCalled();

    await userEvent.click(screen.getByText('Feed the dogs'));
    expect(onTick).toHaveBeenCalledTimes(1);
  });

  it('never turns on when the screen has no voice', async () => {
    const { speaker, said } = recordingSpeaker(false);
    const onTick = vi.fn();
    renderUi(<Wall onTick={onTick} />, { speaker });
    await userEvent.click(screen.getByRole('button', { name: 'Read to me' }));
    expect(screen.getByRole('button', { name: 'Read to me' })).toBeInTheDocument();

    await userEvent.click(screen.getByText('Feed the dogs'));
    expect(onTick).toHaveBeenCalledTimes(1);
    expect(said).toEqual([]);
  });
});
