import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { Text } from '@/shared/ds';
import { defineModule } from './module';
import type { Metric } from './metric';
import { useFollowed } from './useFollowed';
import type { Followed } from './useFollowed';
import { ageWords } from './ageWords';
import { WidgetTile } from './WidgetTile';

// The fixtures' frozen server clock.
const NOW = Date.parse('2026-12-14T16:05:00Z');

const pot: Metric = {
  id: 'pot',
  name: 'Camp pot',
  group: 'Money',
  kind: 'limit',
  reading: { percent: 60, value: 3, of: 5, unit: { kind: 'count', one: 'job', many: 'jobs' } },
};

function Tile({ id }: { id: string }) {
  const followed = useFollowed(id);
  return (
    <WidgetTile label="Linked" followed={followed} ifUnlinked={<Text>By hand</Text>}>
      {(metric) => <Text>{`Value ${metric.name}`}</Text>}
    </WidgetTile>
  );
}

const moduleReading = (read: () => Promise<readonly Metric[]>) =>
  defineModule({ id: 'money', name: 'Money', metrics: { queryKey: ['money', 'metrics'], read } });

describe('useFollowed', () => {
  it('is unlinked when nothing is followed', () => {
    renderUi(<Tile id="" />, { modules: [moduleReading(() => Promise.resolve([pot]))] });
    expect(screen.getByText('By hand')).toBeVisible();
  });

  it('is loading, then the value', async () => {
    renderUi(<Tile id="pot" />, { modules: [moduleReading(() => Promise.resolve([pot]))] });
    expect(screen.getByText('Loading')).toBeVisible();
    expect(await screen.findByText('Value Camp pot')).toBeVisible();
  });

  it.each([
    {
      case: 'the number is not sent',
      id: 'closed',
      modules: [moduleReading(() => Promise.resolve([pot]))],
    },
    { case: 'no module sends numbers', id: 'pot', modules: [] },
  ])(
    'is not available when $case, in one sentence for anyone but a parent',
    async ({ id, modules }) => {
      renderUi(<Tile id={id} />, { modules });
      expect(await screen.findByText('Not available here')).toBeVisible();
    },
  );

  it.each([
    { case: 'hidden from this reader', reason: undefined },
    { case: 'truly gone', reason: 'gone' as const },
    { case: 'its module off', reason: 'off' as const },
  ])('says the same one sentence to anyone but a parent when it is $case', async ({ reason }) => {
    const followed: Followed = { state: 'unavailable', ...(reason && { reason }) };
    renderUi(
      <WidgetTile label="Linked" followed={followed} ifUnlinked={<Text>By hand</Text>}>
        {() => <Text>Value</Text>}
      </WidgetTile>,
    );
    expect(await screen.findByText('Not available here')).toBeVisible();
    expect(screen.queryByText('This is no longer there')).not.toBeInTheDocument();
    expect(screen.queryByText('Its module is off')).not.toBeInTheDocument();
  });

  it.each([
    { reason: undefined, title: 'This is no longer there' },
    { reason: 'gone' as const, title: 'This is no longer there' },
    { reason: 'off' as const, title: 'Its module is off' },
  ])('tells a parent why when the reason is $reason', async ({ reason, title }) => {
    stubApi({
      'GET /session': () => session({ kind: 'pin', personId: 1, role: 'parent', canAdmin: true }),
    });
    const followed: Followed = { state: 'unavailable', ...(reason && { reason }) };
    renderUi(
      <WidgetTile label="Linked" followed={followed} ifUnlinked={<Text>By hand</Text>}>
        {() => <Text>Value</Text>}
      </WidgetTile>,
    );
    expect(await screen.findByText(title)).toBeVisible();
    expect(screen.queryByText('Not available here')).not.toBeInTheDocument();
  });

  it('tells a parent what is not available, and how to pick again', async () => {
    stubApi({
      'GET /session': () => session({ kind: 'pin', personId: 1, role: 'parent', canAdmin: true }),
    });
    renderUi(<Tile id="closed" />, { modules: [moduleReading(() => Promise.resolve([pot]))] });
    expect(await screen.findByText('This is no longer there')).toBeVisible();
  });

  it.each([
    {
      case: 'nothing read yet says so, never a 0',
      standing: { is: 'empty' } as const,
      shows: ['Nothing yet'],
      hides: 'Value Camp pot',
    },
    {
      case: 'an old reading keeps its number and says its age',
      standing: { is: 'stale', asOf: NOW - 2 * 3_600_000 } as const,
      shows: ['Value Camp pot', 'Last read 2 hours ago'],
      hides: 'Nothing yet',
    },
    {
      case: 'a part gone keeps its number with a quiet note',
      standing: { is: 'partial' } as const,
      shows: ['Value Camp pot', 'Part of this has gone'],
      hides: 'Nothing yet',
    },
  ])('$case', async ({ standing, shows, hides }) => {
    renderUi(<Tile id="pot" />, {
      modules: [moduleReading(() => Promise.resolve([{ ...pot, standing }]))],
    });
    for (const words of shows) expect(await screen.findByText(words)).toBeVisible();
    expect(screen.queryByText(hides)).not.toBeInTheDocument();
  });

  it.each([
    { milliseconds: 20_000, words: 'just now' },
    { milliseconds: 60_000, words: '1 minute ago' },
    { milliseconds: 45 * 60_000, words: '45 minutes ago' },
    { milliseconds: 3_600_000, words: '1 hour ago' },
    { milliseconds: 30 * 3_600_000, words: '1 day ago' },
    { milliseconds: 72 * 3_600_000, words: '3 days ago' },
  ])('writes an age of $milliseconds ms as "$words"', ({ milliseconds, words }) => {
    expect(ageWords(milliseconds)).toBe(words);
  });

  it('has failed when the module cannot be reached, and tries again', async () => {
    let isUp = false;
    const read = () =>
      isUp ? Promise.resolve([pot]) : Promise.reject(new Error('Money is down.'));
    renderUi(<Tile id="pot" />, { modules: [moduleReading(read)] });
    expect(await screen.findByRole('alert')).toHaveTextContent('Money is down.');
    isUp = true;
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('Value Camp pot')).toBeVisible();
  });
});
