import { use } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { outputAsks } from '@/lib/outputAsks';
import { keysFor, qk } from '@/lib/queryKeys';
import type {
  GoalUnit,
  Output,
  OutputAnswer,
  OutputAsk,
  OutputReaders,
  OutputStatus,
} from '@/lib/wire';
import { MONTHS } from '@/lib/dates';
import type { NumberUnit, TrendPoint } from '@/shared/ds';
import type { Followed } from './useFollowed';
import type { Metric, MetricReading } from './metric';
import { useRegistry } from './registry';
import { SampleMetric } from './sampleMetric';

/**
The most asks the server takes in one read.
*/
const MOST_ASKS = 32;

/**
An ask written one way, whatever order its fields were set in, so two tiles
that ask the same thing share one query.
*/
function normal(ask: OutputAsk): OutputAsk {
  const picked = Object.fromEntries(
    Object.entries(ask.picked ?? {})
      .toSorted(([a], [b]) => a.localeCompare(b))
      .map(([field, values]) => [field, values.toSorted((a, b) => a.localeCompare(b))]),
  );
  return {
    key: ask.key,
    ...(Object.keys(picked).length > 0 && { picked }),
    ...(ask.personId !== undefined && ask.personId !== 0 && { personId: ask.personId }),
    ...(ask.window !== undefined && { window: ask.window }),
    ...(ask.byDay === true && { byDay: true }),
  };
}

/**
The module an output belongs to: the first part of its key, "money" in
"money.used". It is also the topic its changes are told on.
*/
function moduleOf(key: string): string {
  return key.split('.', 1)[0] ?? key;
}

/**
The query key of one output: under its module's root, so a change the module
tells of reads it again, and one key for each ask.
*/
export function outputKey(ask: OutputAsk) {
  return keysFor(moduleOf(ask.key)).sub('output', { ask: JSON.stringify(normal(ask)) });
}

interface Waiting {
  ask: OutputAsk;
  resolve: (answer: OutputAnswer) => void;
  reject: (error: unknown) => void;
}

const queue: { waiting: Waiting[]; isQueued: boolean } = { waiting: [], isQueued: false };

/**
Sends every ask gathered since the last read, up to the most the server takes
in each request. Every tile drawn in one go is asked for in one read.
*/
async function flush() {
  queue.isQueued = false;
  const batch = queue.waiting;
  queue.waiting = [];
  for (let start = 0; start < batch.length; start += MOST_ASKS) {
    const part = batch.slice(start, start + MOST_ASKS);
    try {
      const { answers } = await api('GET /outputs/read', {
        query: outputAsks(part.map((each) => each.ask)),
      });
      for (const [index, each] of part.entries()) {
        const answer = answers[index];
        if (answer) each.resolve(answer);
        else each.reject(new Error('outputs: the server sent fewer answers than asks'));
      }
    } catch (error) {
      for (const each of part) each.reject(error);
    }
  }
}

/**
One output's answer, read together with every other ask made in the same
turn.
*/
function readOutput(ask: OutputAsk): Promise<OutputAnswer> {
  return new Promise((resolve, reject) => {
    queue.waiting.push({ ask, resolve, reject });
    if (queue.isQueued) return;
    queue.isQueued = true;
    setTimeout(() => void flush(), 0);
  });
}

/**
An output's unit as the number writer takes it.
*/
function unitOf(unit: GoalUnit | undefined): NumberUnit {
  if (unit?.kind === 'money') return { kind: 'money' };
  if (unit?.kind === 'percent') return { kind: 'percent' };
  const many = unit?.label ?? '';
  return { kind: 'count', one: unit?.labelOne ?? many, many, decimals: unit?.decimals ?? 0 };
}

const TONES: Record<OutputStatus['tone'], NonNullable<MetricReading['status']>['tone']> = {
  quiet: 'plain',
  calm: 'plain',
  good: 'good',
  attention: 'attention',
  alert: 'urgent',
};

function clamped(percent: number): number {
  return Math.min(100, Math.max(0, percent));
}

/**
How far along a number is: its share of what it is out of, or itself when it
is a percent out of nothing.
*/
function percentOf(value: number, of: number | undefined, unit: GoalUnit | undefined): number {
  if (of) return clamped((value / of) * 100);
  return unit?.kind === 'percent' ? clamped(value) : 0;
}

/**
The months an answer carries, oldest first, as a chart draws them: "Mar".
*/
function historyOf(answer: OutputAnswer): TrendPoint[] | undefined {
  return answer.months?.map((each) => ({
    label: MONTHS.short[Number(each.month.slice(5, 7)) - 1] ?? '',
    value: each.valueMilli / 1000,
  }));
}

/**
An answer that carries a number, as the tile draws it, under the name of the
module it comes from.
*/
function metricOf(answer: OutputAnswer, group: string): Metric {
  const value = (answer.valueMilli ?? 0) / 1000;
  // The server sends null, not nothing, when there is nothing it is out of.
  const of = typeof answer.ofMilli === 'number' ? answer.ofMilli / 1000 : undefined;
  const history = historyOf(answer);
  return {
    id: answer.key,
    name: answer.name,
    group,
    reading: {
      percent: percentOf(value, of, answer.unit),
      value,
      ...(of !== undefined && { of }),
      unit: unitOf(answer.unit),
      ...(answer.days && {
        days: answer.days.map((day) => ({ on: day.on, value: day.valueMilli / 1000 })),
      }),
      ...(answer.facts && { facts: answer.facts.map((fact) => fact.words) }),
      ...(answer.words !== '' && { words: answer.words }),
      ...(answer.status && {
        status: { tone: TONES[answer.status.tone], label: answer.status.words },
      }),
      ...(history && { history }),
    },
  };
}

/**
Where an answer stands, in the standings every linked tile draws. `group` is
the name of the module it comes from: "Money".
*/
export function followedOf(answer: OutputAnswer, retry: () => void, group = ''): Followed {
  switch (answer.standing) {
    case 'ok': {
      return { state: 'ready', metric: metricOf(answer, group) };
    }
    case 'stale': {
      const asOf = answer.asOf === undefined ? NaN : Date.parse(answer.asOf);
      return {
        state: 'ready',
        metric: {
          ...metricOf(answer, group),
          ...(Number.isFinite(asOf) && { standing: { is: 'stale', asOf } }),
        },
      };
    }
    case 'partial': {
      return {
        state: 'ready',
        metric: { ...metricOf(answer, group), standing: { is: 'partial' } },
      };
    }
    case 'empty': {
      return { state: 'empty', metric: { ...metricOf(answer, group), standing: { is: 'empty' } } };
    }
    case 'failed': {
      return { state: 'failed', error: new Error(answer.detail), retry };
    }
    case 'unavailable': {
      return answer.reason
        ? { state: 'unavailable', reason: answer.reason }
        : { state: 'unavailable' };
    }
  }
}

/**
The output a tile follows, by what it asks: read with every other ask on the
screen in one request, kept under its own key. Nothing is asked while `ask`
is undefined.
*/
export function useOutput(ask: OutputAsk | undefined): Followed {
  const { modules } = useRegistry();
  const sample = use(SampleMetric);
  const group = modules.find((each) => each.id === moduleOf(ask?.key ?? ''))?.name ?? '';
  const query = useQuery({
    queryKey: ask ? outputKey(ask) : ['outputs', 'none'],
    queryFn: () => (ask ? readOutput(normal(ask)) : Promise.reject(new Error('outputs: no ask'))),
    enabled: ask !== undefined && sample === undefined,
    retry: false,
  });
  if (ask === undefined) return { state: 'unlinked' };
  const retry = () => void query.refetch();
  if (sample !== undefined) return followedOf(sample, retry, group);
  if (query.isPending)
    return { state: 'loading', isFetching: query.fetchStatus === 'fetching', retry };
  if (query.isError) return { state: 'failed', error: query.error, retry };
  return followedOf(query.data, retry, group);
}

/**
The outputs a reader may link a tile to, as the server sends them: only those
they may read. Nothing is asked while `isWanted` is false.
*/
export function useOutputList(isWanted = true): readonly Output[] {
  return useOutputsSaid(isWanted) ?? [];
}

/**
The outputs the server offers this reader, or nothing until it has answered
or when it fails.
*/
export function useOutputsSaid(isWanted: boolean): readonly Output[] | undefined {
  const query = useQuery({
    queryKey: qk.outputs.all(),
    queryFn: () => api('GET /outputs'),
    enabled: isWanted,
    retry: false,
  });
  return query.data?.outputs;
}

/**
Who would see a tile shown while `ask` passes: the people the server says may
read it, and whether a wall with nobody signed in may. Nothing is asked while
`ask` is undefined.
*/
export function useOutputReaders(ask: OutputAsk | undefined): OutputReaders | undefined {
  const said = ask ? JSON.stringify(normal(ask)) : '';
  const query = useQuery({
    queryKey: qk.outputs.sub('readers', { ask: said }),
    queryFn: () => api('GET /outputs/readers', { query: { ask: said } }),
    enabled: ask !== undefined,
    retry: false,
  });
  return query.data;
}
