import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { Speaker } from '@/shared/read/speech';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { Dock } from './Dock';

function quietSpeaker(hasVoice = true): Speaker {
  return { available: () => hasVoice, speak: vi.fn(), cancel: vi.fn() };
}

describe('Dock', () => {
  it('links to every wall area and marks the one the screen belongs to', async () => {
    stubApi();
    renderUi(<Dock active="goals" />);
    const dock = screen.getByRole('navigation', { name: 'Wall' });
    for (const [label, href] of [
      ['Today', '/'],
      ['Calendar', '/calendar'],
      ['Chores', '/chores'],
      ['Meals', '/meals'],
      ['Goals', '/goals'],
      ['House', '/house'],
      ['Movies', '/movies'],
      ['Money', '/money'],
    ] as const) {
      expect(within(dock).getByRole('link', { name: label })).toHaveAttribute('href', href);
    }
    expect(within(dock).getByRole('link', { name: 'Goals' })).toHaveAttribute(
      'aria-current',
      'page',
    );
    expect(within(dock).getByRole('link', { name: 'Today' })).not.toHaveAttribute('aria-current');
    await screen.findByText('Tap your face');
  });

  it("shows everyone's face with how many things each has left", async () => {
    stubApi();
    renderUi(<Dock />);
    expect(await screen.findByRole('link', { name: 'Colton, 3 left' })).toHaveAttribute(
      'href',
      '/me/1',
    );
    expect(screen.getByRole('link', { name: 'Haley, 7 left' })).toHaveAttribute('href', '/me/2');
    expect(screen.getByRole('link', { name: 'Philip, 7 left' })).toHaveAttribute('href', '/me/3');
    expect(screen.getByRole('link', { name: 'Winston, 6 left' })).toHaveAttribute('href', '/me/4');
  });

  it('rings the face of whoever the dashboard belongs to, and no other', async () => {
    stubApi();
    renderUi(<Dock me={3} />);
    const philip = await screen.findByRole('link', { name: 'Philip, 7 left' });
    const winston = screen.getByRole('link', { name: 'Winston, 6 left' });
    const ringed = philip.firstElementChild?.className ?? '';
    const plain = winston.firstElementChild?.className ?? '';
    expect(ringed).not.toBe(plain);
    expect(ringed.startsWith(plain)).toBe(true);
  });

  it('opens a face with no PIN', async () => {
    stubApi();
    renderUi(<Dock />, { route: '/', path: '/' });
    await userEvent.click(await screen.findByRole('link', { name: 'Winston, 6 left' }));
    expect(screen.getByText('Went to /me/4')).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('turns Read to me on and off', async () => {
    stubApi();
    const speaker = quietSpeaker();
    renderUi(<Dock />, { speaker });
    const read = screen.getByRole('button', { name: 'Read to me' });
    expect(read).toHaveAttribute('aria-pressed', 'false');

    await userEvent.click(read);
    expect(read).toHaveAttribute('aria-pressed', 'true');
    expect(speaker.speak).toHaveBeenCalledWith('Read to me is on. Tap anything to hear it.');

    // The button is the one thing a tap still works on while reading.
    await userEvent.click(read);
    expect(read).toHaveAttribute('aria-pressed', 'false');
    expect(speaker.cancel).toHaveBeenCalled();
  });

  it('says so when the screen has no voice', () => {
    stubApi();
    renderUi(<Dock />, { speaker: quietSpeaker(false) });
    expect(screen.getByRole('button', { name: 'This screen has no voice yet' })).toBeDisabled();
  });

  it('calls onTalk from Talk to me', async () => {
    stubApi();
    const onTalk = vi.fn();
    renderUi(<Dock onTalk={onTalk} />);
    await userEvent.click(screen.getByRole('button', { name: 'Talk to me' }));
    expect(onTalk).toHaveBeenCalledTimes(1);
  });

  it('says so when the family cannot be loaded, and keeps the rest', async () => {
    stubApi({ 'GET /api/v1/people': () => json({ detail: 'Database is down' }, 500) });
    renderUi(<Dock active="today" />);
    expect(await screen.findByRole('alert')).toHaveTextContent('Database is down');
    expect(screen.getByRole('link', { name: 'Calendar' })).toBeInTheDocument();
  });
});
