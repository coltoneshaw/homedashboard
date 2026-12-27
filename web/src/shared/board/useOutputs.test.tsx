import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { OutputAnswer, OutputAsk } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { refuse, requestsSeen } from '@/test/stubApi';
import { Text, writeNumber } from '@/shared/ds';
import { goalUnit, outputAnswer, outputAsk, outputMonth, outputStatus } from '@/test/wireFixtures';
import { useFollowed } from './useFollowed';
import { followedOf, outputKey } from './useOutputs';

function answer(overrides: Partial<OutputAnswer> = {}): OutputAnswer {
  return outputAnswer({
    key: 'fitness.miles',
    standing: 'ok',
    name: 'Miles run',
    unit: goalUnit({ kind: 'distance', label: 'mi', decimals: 1, stepMilli: 100 }),
    valueMilli: 12_500,
    ofMilli: 50_000,
    words: '12.5 of 50 mi',
    status: outputStatus({ tone: 'good', words: 'On pace' }),
    detail: '',
    ...overrides,
  });
}

const retry = () => undefined;

// What the server sends for a number out of nothing: null, not a missing field.
const outOfNothing = JSON.parse('{"ofMilli":null}') as Partial<OutputAnswer>;

describe('followedOf', () => {
  it.each([
    { standing: 'ok', state: 'ready', is: undefined },
    { standing: 'partial', state: 'ready', is: 'partial' },
    { standing: 'empty', state: 'empty', is: 'empty' },
  ] as const)('reads $standing as $state', ({ standing, state, is }) => {
    const followed = followedOf(answer({ standing }), retry);
    expect(followed.state).toBe(state);
    if (followed.state !== 'ready' && followed.state !== 'empty') return;
    expect(followed.metric.standing?.is).toBe(is);
    expect(followed.metric.reading).toMatchObject({
      value: 12.5,
      of: 50,
      percent: 25,
      unit: { kind: 'count', one: 'mi', many: 'mi', decimals: 1 },
      status: { tone: 'good', label: 'On pace' },
    });
  });

  it.each([
    { labelOne: 'job', value: 1, says: 'job' },
    { labelOne: 'job', value: 0, says: 'jobs' },
    { labelOne: 'job', value: 2, says: 'jobs' },
    { labelOne: undefined, value: 1, says: 'jobs' },
  ])('writes $value with labelOne $labelOne as $says', ({ labelOne, value, says }) => {
    const jobs = { kind: 'count' as const, label: 'jobs', decimals: 0, stepMilli: 1000 };
    const unit = labelOne === undefined ? jobs : { ...jobs, labelOne };
    const followed = followedOf(answer({ unit, ...outOfNothing, valueMilli: value * 1000 }), retry);
    if (followed.state !== 'ready' && followed.state !== 'empty') throw new Error(followed.state);
    const { reading } = followed.metric;
    expect(writeNumber({ value: reading.value, unit: reading.unit }).small).toBe(says);
  });

  it('is out of nothing when the server sends null', () => {
    const followed = followedOf(answer(outOfNothing), retry);
    if (followed.state !== 'ready') throw new Error(followed.state);
    expect(followed.metric.reading.of).toBeUndefined();
  });

  it('keeps when a stale number was read', () => {
    const followed = followedOf(answer({ standing: 'stale', asOf: '2026-12-14T16:00:00Z' }), retry);
    expect(followed).toMatchObject({
      state: 'ready',
      metric: { standing: { is: 'stale', asOf: Date.parse('2026-12-14T16:00:00Z') } },
    });
  });

  it.each([
    { kind: 'money', unit: { kind: 'money' } },
    { kind: 'percent', unit: { kind: 'percent' } },
  ] as const)('writes a $kind number as $kind', ({ kind, unit }) => {
    const followed = followedOf(
      answer({ unit: goalUnit({ kind, label: '', decimals: 0, stepMilli: 1000 }) }),
      retry,
    );
    expect(followed).toMatchObject({ metric: { reading: { unit } } });
  });

  it.each([
    { tone: 'quiet', is: 'plain' },
    { tone: 'calm', is: 'plain' },
    { tone: 'attention', is: 'attention' },
    { tone: 'alert', is: 'urgent' },
  ] as const)('draws a $tone status as $is', ({ tone, is }) => {
    const followed = followedOf(answer({ status: outputStatus({ tone, words: 'x' }) }), retry);
    expect(followed).toMatchObject({ metric: { reading: { status: { tone: is } } } });
  });

  it.each([
    {
      case: 'failed',
      given: answer({ standing: 'failed', name: '', detail: 'Strava could not be reached.' }),
      want: { state: 'failed', error: new Error('Strava could not be reached.') },
    },
    {
      case: 'unavailable to a parent',
      given: answer({ standing: 'unavailable', name: '', reason: 'off' }),
      want: { state: 'unavailable', reason: 'off' },
    },
    {
      case: 'unavailable to anyone else',
      given: answer({ standing: 'unavailable', name: '', detail: 'This is not available.' }),
      want: { state: 'unavailable' },
    },
    {
      case: 'a percent out of nothing as how far along it is',
      given: answer({
        unit: goalUnit({ kind: 'percent', label: '%', decimals: 0, stepMilli: 1000 }),
        valueMilli: 74_000,
        ...outOfNothing,
      }),
      want: { state: 'ready', metric: { reading: { percent: 74, value: 74 } } },
    },
    {
      case: 'a percent over 100 as full',
      given: answer({
        unit: goalUnit({ kind: 'percent', label: '%', decimals: 0, stepMilli: 1000 }),
        valueMilli: 130_000,
        ...outOfNothing,
      }),
      want: { state: 'ready', metric: { reading: { percent: 100, value: 130 } } },
    },
    {
      case: 'its months as a history, oldest first',
      given: answer({
        months: [
          outputMonth({ month: '2026-11-01', valueMilli: 92_500 }),
          outputMonth({ month: '2026-12-01', valueMilli: 62_000 }),
        ],
      }),
      want: {
        state: 'ready',
        metric: {
          reading: {
            history: [
              { label: 'Nov', value: 92.5 },
              { label: 'Dec', value: 62 },
            ],
          },
        },
      },
    },
  ])('reads $case', ({ given, want }) => {
    expect(followedOf(given, retry)).toMatchObject(want);
  });

  it('names the module it comes from, and carries no history without months', () => {
    const { months: _none, ...noMonths } = answer();
    const followed = followedOf(noMonths, retry, 'Fitness');
    expect(followed).toMatchObject({ state: 'ready', metric: { group: 'Fitness' } });
    expect(followed.state === 'ready' && followed.metric.reading.history).toBe(undefined);
  });
});

describe('outputKey', () => {
  it('is under the module, the same however the ask was written', () => {
    const one: OutputAsk = outputAsk({
      key: 'goals.done',
      picked: { goal: ['2', '1'], kind: ['a'] },
      personId: 0,
    });
    const two: OutputAsk = outputAsk({
      picked: { kind: ['a'], goal: ['1', '2'] },
      key: 'goals.done',
    });
    expect(outputKey(one)[0]).toBe('goals');
    expect(outputKey(one)).toEqual(outputKey(two));
  });
});

function Probe({ follow }: { follow: OutputAsk }) {
  const followed = useFollowed(follow);
  return (
    <Text>
      {followed.state === 'ready'
        ? `${followed.metric.name} ${followed.metric.reading.value}`
        : followed.state}
    </Text>
  );
}

describe('useFollowed with an output', () => {
  it('asks for every tile on the screen in one read, each its own answer', async () => {
    const read = vi.fn((asks: readonly OutputAsk[]) => ({
      answers: asks.map(({ key }) => {
        return answer({ key, name: key, valueMilli: key.length * 1000 });
      }),
    }));
    stubApi({
      'GET /outputs/read': ({ query }) => read(JSON.parse(query.get('ask') ?? '[]') as OutputAsk[]),
    });
    renderUi(
      <>
        <Probe follow={outputAsk({ key: 'fitness.miles', window: 'week' })} />
        <Probe follow={outputAsk({ key: 'money.left', personId: 3 })} />
      </>,
    );
    expect(await screen.findByText('fitness.miles 13')).toBeVisible();
    expect(screen.getByText('money.left 10')).toBeVisible();
    expect(read).toHaveBeenCalledOnce();
    expect(read).toHaveBeenCalledWith([
      { key: 'fitness.miles', window: 'week' },
      { key: 'money.left', personId: 3 },
    ]);
    expect(requestsSeen().filter((line) => line.includes('/outputs/read'))).toHaveLength(1);
  });

  it('is failed when the read is refused', async () => {
    stubApi({ 'GET /outputs/read': () => refuse(422, 'That ask is not one the server reads.') });
    renderUi(<Probe follow={outputAsk({ key: 'fitness.miles' })} />);
    expect(await screen.findByText('failed')).toBeVisible();
  });
});
