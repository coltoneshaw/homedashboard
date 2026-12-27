import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import type { MoneyCheckin } from '@/lib/wire';
import { moneyCheckin, moneyCheckinNote, session } from '@/test/wireFixtures';
import { CheckinSheet } from './CheckinSheet';
import { CheckinTile } from './CheckinTile';

const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });

describe('Check-in tile', () => {
  it.each([
    [{}, '4 steps', 'Start'],
    [{ notes: [moneyCheckinNote()] }, 'Step 2 of 4', 'Continue'],
    [{ notes: [moneyCheckinNote({ step: 'budget', body: 'Tight' })] }, 'Step 1 of 4', 'Continue'],
    [
      {
        notes: [
          moneyCheckinNote({ body: 'a' }),
          moneyCheckinNote({ step: 'budget', body: 'b' }),
          moneyCheckinNote({ step: 'savings', body: 'c' }),
          moneyCheckinNote({ step: 'waiting', body: 'd' }),
        ],
      },
      'Step 4 of 4',
      'Continue',
    ],
    [{ finished: true, readOnly: true }, 'Done', 'Read it'],
  ] satisfies [Partial<MoneyCheckin>, string, string][])(
    'with %j says %s and offers %s',
    async (overrides, words, button) => {
      stubApi({ 'GET /session': parent, 'GET /money/checkin': () => moneyCheckin(overrides) });
      renderUi(<CheckinTile />);
      expect(await screen.findByText(words)).toBeInTheDocument();
      expect(screen.getByRole('button', { name: button })).toBeInTheDocument();
    },
  );

  it('names the month under review', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/checkin': () => moneyCheckin() });
    renderUi(<CheckinTile />);
    expect(await screen.findByText('Check-in, November')).toBeInTheDocument();
  });
});

describe('Check-in sheet', () => {
  it('walks the steps, saves notes with Next and finishes on the last', async () => {
    const user = userEvent.setup();
    const finished: string[] = [];
    const saved: string[] = [];
    const closed: string[] = [];
    stubApi({
      'GET /session': parent,
      'GET /money/checkin': () =>
        moneyCheckin({ last: [moneyCheckinNote({ body: 'Slow start' })] }),
      'PUT /money/checkin/{month}/notes/{step}': ({ path, body }) => {
        saved.push(`${path['step'] ?? ''}:${body.body}`);
      },
      'POST /money/checkin/{month}/finish': ({ path }) => {
        finished.push(path['month'] ?? '');
      },
    });
    renderUi(
      <CheckinSheet
        subject=""
        onClose={() => {
          closed.push('closed');
        }}
      />,
    );
    expect(await screen.findByText('Slow start')).toBeInTheDocument();
    expect(screen.getByText("Last month's note")).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Save note' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Finish' })).not.toBeInTheDocument();
    await user.type(screen.getByRole('textbox', { name: 'Notes for next month' }), 'Fine');
    await user.click(screen.getByRole('button', { name: 'Next' }));
    await user.click(await screen.findByRole('button', { name: 'Back' }));
    await user.click(await screen.findByRole('button', { name: 'Next' }));
    await user.click(await screen.findByRole('button', { name: 'Next' }));
    await user.click(await screen.findByRole('button', { name: 'Next' }));
    await user.click(await screen.findByRole('button', { name: 'Finish' }));
    await waitFor(() => {
      expect(closed).toEqual(['closed']);
    });
    expect(saved).toEqual(['goals:Fine']);
    expect(finished).toEqual(['2026-11']);
  });

  it('opens at the first step without a saved note', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/checkin': () => moneyCheckin({ notes: [moneyCheckinNote()] }),
    });
    renderUi(<CheckinSheet subject="" onClose={() => undefined} />);
    expect(await screen.findByRole('button', { name: 'Back' })).toBeInTheDocument();
    expect(screen.getByRole('textbox')).toHaveValue('');
  });

  it('keeps the note field inside the screen so the foot bar stays in view', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/checkin': () => moneyCheckin() });
    renderUi(<CheckinSheet subject="" onClose={() => undefined} />);
    const field = await screen.findByRole('textbox');
    const box = field.closest<HTMLElement>('[data-note-field]');
    expect(box?.getAttribute('style')).toContain('55dvh');
    expect(box?.style.overflowY).toBe('auto');
  });

  it('shows a finished month read only', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/checkin': () =>
        moneyCheckin({
          finished: true,
          readOnly: true,
          notes: [moneyCheckinNote({ body: 'All good' })],
        }),
    });
    renderUi(<CheckinSheet subject="" onClose={() => undefined} />);
    expect(await screen.findByText('All good')).toBeInTheDocument();
    expect(screen.getByText('This check-in is finished')).toBeInTheDocument();
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
  });
});
