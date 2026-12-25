import { onlineManager, useQueryClient } from '@tanstack/react-query';
import type { QueryClient } from '@tanstack/react-query';
import { screen, within, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useEffect } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { VoiceConfirm, VoiceHeard } from '@/lib/wire';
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

const heard: VoiceHeard = {
  heard: 'add milk and remind Wren to feed the dog',
  items: [
    {
      kind: 'grocery',
      summary: 'Add milk to the groceries',
      fields: { name: 'milk' },
      isSure: true,
    },
    {
      kind: 'todo',
      summary: 'Feed the dog for Wren',
      fields: { title: 'Feed the dog' },
      isSure: false,
      guessed: [{ field: 'personId', heard: 'wrenn', name: 'Wren' }],
    },
  ],
  unclear: [],
};

function show(listen: () => VoiceHeard | Response, confirmed: VoiceConfirm[] = []) {
  renderModule(HOST, {
    at: AT,
    beside: [voiceModule],
    who: 'kid',
    api: {
      'POST /voice/listen': listen,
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
    show(() => heard, confirmed);
    expect(await screen.findByText('“add milk and remind Wren to feed the dog”')).toBeVisible();
    expect(screen.getByText('Wren?')).toBeVisible();
    expect(screen.getByRole('checkbox', { name: /Feed the dog/ })).not.toBeChecked();
    const user = userEvent.setup();
    await user.click(screen.getByRole('button', { name: 'Add 1' }));
    expect(await screen.findByText('Added grocery')).toBeVisible();
    expect(confirmed).toEqual([{ items: [{ kind: 'grocery', fields: { name: 'milk' } }] }]);
  });

  it('adds nothing until a person presses Add', async () => {
    const confirmed: VoiceConfirm[] = [];
    show(() => heard, confirmed);
    await screen.findByText('Wren?');
    expect(confirmed).toEqual([]);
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
    show(() => heard);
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
    show(() => heard);
    expect(await screen.findByText('“add milk and remind Wren to feed the dog”')).toBeVisible();
    const writes = client.held?.getMutationCache().getAll() ?? [];
    expect(writes.every((write) => write.state.variables === undefined)).toBe(true);
  });

  it('never queues the recording for a network that comes back after Close', async () => {
    let sent = 0;
    mic.record.mockResolvedValue(new Blob(['x']));
    show(() => {
      sent += 1;
      return heard;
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
      await user.click(
        within(screen.getByRole('dialog')).getByText('Close', { selector: 'button *' }),
      );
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
