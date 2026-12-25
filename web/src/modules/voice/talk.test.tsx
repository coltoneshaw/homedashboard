import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import type { VoiceConfirm, VoiceHear, VoiceProposal } from '@/lib/wire';
import { defineModule, SheetHost } from '@/shared/board';
import { voiceModule } from './module';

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
          <SheetHost />
        </>
      ),
    },
  ],
});

const AT = '/?sheet=voice.talk&subject=1';

const proposal: VoiceProposal = {
  items: [
    { kind: 'grocery', summary: 'Add milk to the groceries', fields: { name: 'milk' } },
    {
      kind: 'todo',
      summary: 'Feed the dog for Wren',
      fields: { title: 'Feed the dog', personId: '4' },
    },
  ],
  unclear: ['the sky is blue'],
};

interface Served {
  onConfirm?: (body: VoiceConfirm) => void;
  hearing?: VoiceProposal | Response;
}

function show({ onConfirm, hearing = proposal }: Served = {}) {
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
        return {
          results: body.items.map((item) => ({
            kind: item.kind,
            isDone: true,
            message: item.kind === 'grocery' ? 'milk' : 'Feed the dog for Wren',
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
    expect(await screen.findByText('milk')).toBeVisible();
    expect(confirmed).toEqual([{ items: [{ kind: 'grocery', fields: { name: 'milk' } }] }]);
    expect(screen.getByRole('button', { name: 'Done' })).toBeVisible();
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

  it('says so when nothing could be placed', async () => {
    show({ hearing: { items: [], unclear: ['what is the weather'] } });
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
});
