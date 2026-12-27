import { useQueryClient } from '@tanstack/react-query';
import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useEffect } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { VoiceConfirm, VoiceConfirmed, VoiceHear, VoiceProposal } from '@/lib/wire';
import { voiceItem, voiceProposal } from '@/test/wireFixtures';
import { defineModule, SheetHost } from '@/shared/board';
import { voiceModule } from './module';

// The client the page runs under, so a test can look at what the caches hold.
const sawClient = vi.fn<(client: QueryClient) => void>();

function Probe() {
  const client = useQueryClient();
  useEffect(() => {
    sawClient(client);
  }, [client]);
  return null;
}

function held(): QueryClient | undefined {
  return sawClient.mock.calls.at(-1)?.[0];
}

// Talk has no page of its own: a screen beside it opens its sheet, as the dock does.
const HOST = defineModule({
  id: 'host',
  name: 'Host',
  routes: [
    {
      path: '/',
      Component: () => (
        <>
          <p>Wall</p>
          <Probe />
          <SheetHost />
        </>
      ),
    },
  ],
});

const AT = '/?sheet=voice.type&subject=1';

const proposal = voiceProposal({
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
      fields: { title: 'Feed the dog', personId: '4' },
      isSure: true,
    }),
  ],
  unclear: ['the sky is blue'],
  placedBy: 'rules',
});

interface Served {
  onConfirm?: (body: VoiceConfirm) => void;
  results?: (body: VoiceConfirm) => VoiceConfirmed['results'];
  hearing?: VoiceProposal | Response;
}

function show({ onConfirm, results, hearing = proposal }: Served = {}) {
  const heard: VoiceHear[] = [];
  renderModule(HOST, {
    at: AT,
    beside: [voiceModule],
    who: 'kid',
    api: {
      'POST /voice/hear': ({ body }) => {
        heard.push(body);
        return hearing;
      },
      'POST /voice/confirm': ({ body }) => {
        onConfirm?.(body);
        if (results) return { results: results(body) };
        return {
          results: body.items.map((item) => ({
            kind: item.kind,
            isDone: true,
            message:
              item.kind === 'grocery'
                ? 'Added milk to the groceries'
                : 'Added the to-do Feed the dog',
          })),
        };
      },
    },
  });
  return heard;
}

async function say(text: string) {
  const user = userEvent.setup();
  await user.type(await screen.findByRole('textbox', { name: /what to add/i }), text);
  await user.click(screen.getByRole('button', { name: 'Show' }));
  return user;
}

describe('Talk', () => {
  it('shows what a sentence made and what it could not place, and adds only what is kept', async () => {
    const confirmed: VoiceConfirm[] = [];
    const heard = show({
      onConfirm: (body) => {
        confirmed.push(body);
      },
    });
    const user = await say('add milk, remind Wren to feed the dog, the sky is blue');
    expect(await screen.findByText('the sky is blue')).toBeVisible();
    expect(heard).toEqual([{ text: 'add milk, remind Wren to feed the dog, the sky is blue' }]);
    // Both are ticked; untick the to-do.
    await user.click(await screen.findByRole('checkbox', { name: 'Feed the dog for Wren' }));
    await user.click(screen.getByRole('button', { name: 'Add 1' }));
    expect(await screen.findByText('Added milk to the groceries')).toBeVisible();
    expect(confirmed).toEqual([{ items: [{ kind: 'grocery', fields: { name: 'milk' } }] }]);
    expect(screen.getAllByRole('button', { name: 'Close' }).length).toBeGreaterThan(0);
  });

  it('offers a guess unticked, keeps the typed sentence above the list, and says how to say it', async () => {
    const confirmed: VoiceConfirm[] = [];
    show({
      onConfirm: (body) => {
        confirmed.push(body);
      },
      hearing: voiceProposal({
        items: [
          voiceItem({
            kind: 'grocery',
            summary: 'Add milk to the groceries',
            fields: { name: 'milk' },
            isSure: false,
          }),
        ],
        unclear: ['what is the weather'],
        placedBy: 'rules',
      }),
    });
    const user = await say('milk, what is the weather');
    const milk = await screen.findByRole('checkbox', { name: 'Add milk to the groceries' });
    expect(milk).not.toBeChecked();
    expect(screen.getByText('milk, what is the weather')).toBeVisible();
    expect(screen.queryByText(/^Try:/)).toBeNull();
    expect(screen.getByRole('button', { name: 'Add' })).toBeVisible();
    await user.click(milk);
    await user.click(screen.getByRole('button', { name: 'Add 1' }));
    await waitFor(() => {
      expect(confirmed).toEqual([{ items: [{ kind: 'grocery', fields: { name: 'milk' } }] }]);
    });
  });

  it('adds nothing until the button is pressed', async () => {
    const confirmed: VoiceConfirm[] = [];
    show({
      onConfirm: (body) => {
        confirmed.push(body);
      },
    });
    await say('add milk');
    expect(await screen.findByRole('button', { name: 'Add 2' })).toBeVisible();
    expect(confirmed).toEqual([]);
  });

  it('shows how to say it in the empty box, not in the answer', async () => {
    show();
    expect(await screen.findByPlaceholderText('add milk to the groceries')).toBeVisible();
  });

  it('says so when nothing could be placed', async () => {
    show({
      hearing: voiceProposal({ items: [], unclear: ['what is the weather'], placedBy: 'rules' }),
    });
    const user = await say('what is the weather');
    expect(await screen.findByText('Nothing to add.')).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByRole('textbox', { name: /what to add/i })).toBeVisible();
  });

  it("shows the server's sentence when it is told to wait", async () => {
    show({ hearing: refuse(429, 'That is a lot of talking. Try again in a minute.') });
    await say('add milk');
    await waitFor(() => {
      expect(screen.getByText('That is a lot of talking. Try again in a minute.')).toBeVisible();
    });
  });

  it("shows the server's own sentence for an item it refused, and the others still go", async () => {
    show({
      results: (body) =>
        body.items.map((item) =>
          item.kind === 'todo'
            ? {
                kind: item.kind,
                isDone: false,
                message: 'Only a parent can give a to-do to someone else.',
              }
            : { kind: item.kind, isDone: true, message: 'Added milk to the groceries' },
        ),
    });
    const user = await say('add milk, remind Wren to feed the dog');
    await user.click(await screen.findByRole('button', { name: 'Add 2' }));
    expect(
      await screen.findByText('Only a parent can give a to-do to someone else.'),
    ).toBeVisible();
    expect(screen.getByText('Added milk to the groceries')).toBeVisible();
  });

  it('keeps nothing once the sheet is closed, and sends nothing when it is closed unfinished', async () => {
    const confirmed: VoiceConfirm[] = [];
    show({
      onConfirm: (body) => {
        confirmed.push(body);
      },
    });
    const user = await say('add milk');
    expect(
      await screen.findByRole('checkbox', { name: 'Add milk to the groceries' }),
    ).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Close' }));
    await waitFor(() => {
      expect(screen.queryByText('Add milk to the groceries')).toBeNull();
    });
    expect(confirmed).toEqual([]);
    // No cache of the page holds the sentence or what was made of it.
    await waitFor(() => {
      expect(held()?.getMutationCache().getAll()).toEqual([]);
    });
    expect(
      JSON.stringify(
        held()
          ?.getQueryCache()
          .getAll()
          .map((each) => each.state.data),
      ),
    ).not.toContain('milk');
  });
});
