import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { OutputAnswer, OutputAsk } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse, requestsSeen } from '@/test/stubApi';
import { goalUnit, outputAnswer, session } from '@/test/wireFixtures';
import { Text } from '@/shared/ds';
import { defineModule } from './module';
import { useFollowed } from './useFollowed';
import type { Followed } from './useFollowed';
import { ageWords } from './ageWords';
import { WidgetTile } from './WidgetTile';

const money = [defineModule({ id: 'money', name: 'Money' })];

function pot(overrides: Partial<OutputAnswer> = {}): OutputAnswer {
  return outputAnswer({
    key: 'money.category.camp',
    standing: 'ok',
    name: 'Camp pot',
    unit: goalUnit({ kind: 'percent', label: '%', decimals: 0, stepMilli: 1000 }),
    valueMilli: 60_000,
    words: 'of the way',
    detail: '',
    ...overrides,
  });
}

/**
Answers every ask with the same answer under the key it was sent with.
*/
function answering(answer: OutputAnswer, more: Parameters<typeof stubApi>[0] = {}) {
  stubApi({
    ...more,
    'GET /outputs/read': ({ query }) => ({
      answers: (JSON.parse(query.get('ask') ?? '[]') as OutputAsk[]).map(({ key }) => ({
        ...answer,
        key,
      })),
    }),
  });
}

function Tile({ id }: { id: string }) {
  const followed = useFollowed(id);
  return (
    <WidgetTile label="Linked" followed={followed} ifUnlinked={<Text>By hand</Text>}>
      {(metric) => <Text>{`Value ${metric.name} in ${metric.group}`}</Text>}
    </WidgetTile>
  );
}

describe('useFollowed', () => {
  it('is unlinked when nothing is followed', () => {
    answering(pot());
    renderUi(<Tile id="" />, { modules: money });
    expect(screen.getByText('By hand')).toBeVisible();
  });

  it('asks for a link saved as words by its key, then names it after its module', async () => {
    answering(pot());
    renderUi(<Tile id="money.category.camp" />, { modules: money });
    expect(screen.getByText('Loading')).toBeVisible();
    expect(await screen.findByText('Value Camp pot in Money')).toBeVisible();
    const asked = requestsSeen().find((line) => line.includes('/outputs/read')) ?? '';
    const ask = new URL(asked.split(' ', 2)[1] ?? '', 'http://localhost').searchParams.get('ask');
    expect(JSON.parse(ask ?? '[]')).toEqual([{ key: 'money.category.camp' }]);
  });

  it('is not available when the number is not sent, in one sentence for anyone but a parent', async () => {
    answering(pot({ standing: 'unavailable', name: '', reason: 'gone' }));
    renderUi(<Tile id="money.category.closed" />, { modules: money });
    expect(await screen.findByText('Not available here')).toBeVisible();
  });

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
    answering(pot({ standing: 'unavailable', name: '', reason: 'gone' }), {
      'GET /session': () => session({ kind: 'pin', personId: 1, role: 'parent', canAdmin: true }),
    });
    renderUi(<Tile id="money.category.closed" />, { modules: money });
    expect(await screen.findByText('This is no longer there')).toBeVisible();
  });

  it.each([
    {
      case: 'nothing read yet says so, never a 0',
      given: { standing: 'empty' } as const,
      shows: ['Nothing yet'],
      hides: 'Value Camp pot in Money',
    },
    {
      case: 'an old reading keeps its number and says its age',
      given: { standing: 'stale', asOf: '2026-12-14T14:05:00Z' } as const,
      shows: ['Value Camp pot in Money', 'Last read 2 hours ago'],
      hides: 'Nothing yet',
    },
    {
      case: 'a part gone keeps its number with a quiet note',
      given: { standing: 'partial' } as const,
      shows: ['Value Camp pot in Money', 'Part of this has gone'],
      hides: 'Nothing yet',
    },
  ])('$case', async ({ given, shows, hides }) => {
    answering(pot(given));
    renderUi(<Tile id="money.category.camp" />, { modules: money });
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

  it('has failed when the read cannot be made, and tries again', async () => {
    stubApi({ 'GET /outputs/read': () => refuse(503, 'Money is down.') });
    renderUi(<Tile id="money.category.camp" />, { modules: money });
    expect(await screen.findByRole('alert')).toHaveTextContent('Money is down.');
    answering(pot());
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('Value Camp pot in Money')).toBeVisible();
  });
});
