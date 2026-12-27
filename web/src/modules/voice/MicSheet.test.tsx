import { onlineManager, useQueryClient } from '@tanstack/react-query';
import type { QueryClient } from '@tanstack/react-query';
import { screen, within, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useEffect } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { VoiceConfirm, VoiceListened, VoiceProposal } from '@/lib/wire';
import { voiceGuess, voiceItem, voiceListened, voiceProposal } from '@/test/wireFixtures';
import { defineModule, SheetHost } from '@/shared/board';
import { voiceModule } from './module';

const mic = vi.hoisted(() => ({
  cancel: vi.fn(),
  record: vi.fn<() => Promise<Blob | undefined>>(),
}));

vi.mock('./listenOnce', () => ({
  listenOnce: () =>
    Promise.resolve({
      recording: mic.record(),
      stop: () => undefined,
      cancel: mic.cancel,
    }),
}));
vi.mock('./wav', async (original) => ({
  ...(await original<Record<string, unknown>>()),
  toWav: () => Promise.resolve(new Uint8Array(4)),
}));

const client = vi.hoisted(() => ({ held: undefined as QueryClient | undefined }));

function Probe() {
  const found = useQueryClient();
  useEffect(() => {
    client.held = found;
  }, [found]);
  return <SheetHost />;
}

const HOST = defineModule({
  id: 'host',
  name: 'Host',
  routes: [{ path: '/', Component: Probe }],
});

const AT = '/?sheet=voice.talk&subject=1';

const WORDS = 'add milk and remind Wren to feed the dog';
const listened = voiceListened({ heard: WORDS });

const heard = voiceProposal({
  items: [
    voiceItem({
      kind: 'grocery',
      summary: 'Add milk to the groceries',
      fields: { name: 'milk' },
      isSure: true,
    }),
    voiceItem({
      kind: 'todo',
      summary: 'Feed the dog for Wren',
      fields: { title: 'Feed the dog' },
      isSure: false,
      guessed: [voiceGuess({ field: 'personId', heard: 'wrenn', name: 'Wren' })],
    }),
  ],
  unclear: [],
  placedBy: 'reader',
});

function show(
  listen: () => VoiceListened | Response,
  confirmed: VoiceConfirm[] = [],
  hear: () => VoiceProposal | Response = () => heard,
) {
  showWith(listen, hear, confirmed);
}

function showWith(
  listen: () => VoiceListened | Response,
  hear: () => VoiceProposal | Response,
  confirmed: VoiceConfirm[] = [],
) {
  renderModule(HOST, {
    at: AT,
    beside: [voiceModule],
    who: 'kid',
    api: {
      'POST /voice/listen': listen,
      'POST /voice/hear': hear,
      'POST /voice/confirm': ({ body }) => {
        confirmed.push(body);
        return {
          results: body.items.map((item) => ({
            kind: item.kind,
            isDone: true,
            message: `Added ${item.kind}`,
          })),
        };
      },
    },
  });
}

describe('Talk, the microphone', () => {
  beforeEach(() => {
    mic.cancel.mockReset();
    mic.record.mockReset();
    mic.record.mockResolvedValue(new Blob(['x']));
  });
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('listens, shows what it heard with a guess unticked, and adds only what is ticked', async () => {
    const confirmed: VoiceConfirm[] = [];
    show(() => listened, confirmed);
    expect(await screen.findByText('“add milk and remind Wren to feed the dog”')).toBeVisible();
    expect(screen.getByText('Wren?')).toBeVisible();
    expect(screen.getByRole('checkbox', { name: /Feed the dog/ })).not.toBeChecked();
    expect(screen.queryByText(/for Wren/)).toBeNull();
    expect(screen.getAllByRole('button', { name: 'Close' })).toHaveLength(1);
    const user = userEvent.setup();
    await user.click(screen.getByRole('button', { name: 'Add 1' }));
    expect(await screen.findByText('Added grocery')).toBeVisible();
    expect(confirmed).toEqual([{ items: [{ kind: 'grocery', fields: { name: 'milk' } }] }]);
  });

  it('adds nothing until a person presses Add', async () => {
    const confirmed: VoiceConfirm[] = [];
    show(() => listened, confirmed);
    await screen.findByText('Wren?');
    expect(confirmed).toEqual([]);
  });

  it('shows the words before the reader answers, and keeps them when it cannot place them', async () => {
    show(
      () => listened,
      [],
      () => refuse(503, 'The reader is down.'),
    );
    expect(await screen.findByText(`“${WORDS}”`)).toBeVisible();
    expect(await screen.findByText('Not understood')).toBeVisible();
    expect(screen.getByText('The reader is down.')).toBeVisible();
    expect(screen.getByText(`“${WORDS}”`)).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });

  it.each([
    ['voice_reader_down', 'The reader is off', 'Try again later.'],
    ['voice_reader_slow', 'That took too long', 'Try again.'],
    ['voice_reader_cut', 'The reader stopped partway', 'Try again.'],
    ['voice_not_understood', 'Nothing to add from that', 'Say it another way.'],
    ['voice_busy', 'The reader is busy', 'Try again in a moment.'],
  ])('says %s as a title and what to do, with the heard words kept', async (type, title, body) => {
    show(
      () => listened,
      [],
      () => refuse(503, 'server words', { type }),
    );
    expect(await screen.findByText(title)).toBeVisible();
    expect(screen.getByText(body)).toBeVisible();
    expect(screen.queryByText('Not understood')).toBeNull();
    expect(screen.getByText(`“${WORDS}”`)).toBeVisible();
  });

  it.each([
    { status: 404, sentence: 'Talk cannot hear yet.' },
    { status: 422, sentence: 'Nothing was heard.' },
    { status: 429, sentence: 'Wait a moment.' },
    { status: 503, sentence: 'Hearing is down.' },
    { status: 423, sentence: 'This screen is locked.' },
  ])('says $sentence on a $status and offers another try', async ({ status, sentence }) => {
    show(() => refuse(status, sentence));
    expect(await screen.findByText(sentence)).toBeVisible();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
  });

  it('keeps no copy of the sound and lets go of the microphone when the sheet closes', async () => {
    const store = vi.spyOn(Storage.prototype, 'setItem');
    mic.record.mockReturnValue(new Promise(() => undefined));
    show(() => listened);
    const user = userEvent.setup();
    await screen.findByText('Listening');
    await user.click(
      within(screen.getByRole('dialog')).getByText('Close', { selector: 'button *' }),
    );
    await waitFor(() => {
      expect(mic.cancel).toHaveBeenCalled();
    });
    expect(JSON.stringify(store.mock.calls)).not.toMatch(/audio|wav|RIFF/i);
  });

  it('holds no reference to the recording once the answer is in', async () => {
    show(() => listened);
    expect(await screen.findByText('“add milk and remind Wren to feed the dog”')).toBeVisible();
    const writes = client.held?.getMutationCache().getAll() ?? [];
    expect(writes.some((write) => write.state.variables instanceof Blob)).toBe(false);
  });

  it('never queues the recording for a network that comes back after Close', async () => {
    let sent = 0;
    mic.record.mockResolvedValue(new Blob(['x']));
    show(() => {
      sent += 1;
      return listened;
    });
    onlineManager.setOnline(false);
    try {
      const user = userEvent.setup();
      expect(await screen.findByText('“add milk and remind Wren to feed the dog”')).toBeVisible();
      expect(
        client.held
          ?.getMutationCache()
          .getAll()
          .some((write) => write.state.isPaused),
      ).toBe(false);
      await user.click(screen.getByRole('button', { name: 'Close' }));
      const before = sent;
      onlineManager.setOnline(true);
      await waitFor(() => {
        expect(client.held?.getMutationCache().getAll()).toEqual([]);
      });
      expect(sent).toBe(before);
    } finally {
      onlineManager.setOnline(true);
    }
  });
});
