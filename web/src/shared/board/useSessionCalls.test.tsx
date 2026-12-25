import { act, screen } from '@testing-library/react';
import { useState } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { requestsSeen, stubApi } from '@/test/stubApi';
import { session } from '@/test/wireFixtures';
import { useSession } from './useSession';

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
});
afterEach(() => {
  vi.useRealTimers();
});

function Reader({ name }: { name: string }) {
  const { data } = useSession();
  return <p>{data ? `${name} sees ${data.kind}` : `${name} waits`}</p>;
}

function Parts() {
  const [more, setMore] = useState(0);
  return (
    <>
      <button
        type="button"
        onClick={() => {
          setMore((n) => n + 1);
        }}
      >
        Mount another part
      </button>
      {Array.from({ length: 1 + more }, (_, at) => (
        <Reader key={at} name={`Part ${String(at + 1)}`} />
      ))}
    </>
  );
}

describe('how often the screen asks who is here', () => {
  it.each([
    { after: 100, asks: 1, when: 'a part that mounts as the first answer lands' },
    { after: 3000, asks: 2, when: 'a part that mounts seconds later (a screen opened)' },
  ])('asks $asks time(s) for $when', async ({ after, asks }) => {
    stubApi({ 'GET /session': () => session({ kind: 'device', canAdmin: false }) });
    renderUi(<Parts />);
    expect(await screen.findByText('Part 1 sees device')).toBeVisible();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(after);
    });
    act(() => {
      screen.getByRole('button', { name: 'Mount another part' }).click();
    });
    expect(await screen.findByText('Part 2 sees device')).toBeVisible();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(50);
    });
    expect(requestsSeen().filter((asked) => asked === 'GET /api/v1/session')).toHaveLength(asks);
  });
});
