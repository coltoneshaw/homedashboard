import { describe, expect, it } from 'vitest';
import { api } from '@/lib/api';
import type { Routes } from '@/lib/routes';
import type {
  GoalAsk,
  GoalDetail,
  GoalEntry,
  GoalEntryList,
  GoalPace,
  GoalRollup,
  GoalRollupPart,
  GoalRunning,
  GoalTrack,
} from '@/lib/wire';
import { stubApi } from '@/test/renderUi';
import { goalDetail, goalEntry, goalEntryList, goalMark, goalTrack } from '@/test/wireFixtures';

/**
The read contract phase 4's widgets are written against (G1 to G8 of the
phase 4 plan). A missing field, enum value, route or query parameter fails
`tsc -b`, not only this run.
*/

describe('the goals read contract', () => {
  it('G1: a track carries its tone', () => {
    // A record keyed by the union is exhaustive and refuses an extra key, so it is the exact set.
    const tones: Record<GoalTrack['tone'], true> = {
      quiet: true,
      calm: true,
      good: true,
      attention: true,
      alert: true,
    };
    expect(Object.keys(tones)).toHaveLength(5);
    expect(goalTrack({ tone: 'alert' }).tone).toBe('alert');
  });

  it('G2: entries can be read across every goal, and for one person', async () => {
    const entry: GoalEntry = goalEntry({ goalId: 7, goalTitle: 'Read 12 books' });
    const list: GoalEntryList = goalEntryList({ entries: [entry], isMoreForParents: true });
    stubApi({
      'GET /goal-entries': ({ query }) => {
        expect(query.get('personId')).toBe('2');
        expect(query.get('from')).toBe('2026-12-01');
        expect(query.get('to')).toBe('2026-12-31');
        return list;
      },
    });
    const answer = await api('GET /goal-entries', {
      query: { from: '2026-12-01', to: '2026-12-31', personId: 2 },
    });
    expect(answer.entries[0]?.goalId).toBe(7);
    expect(answer.entries[0]?.goalTitle).toBe('Read 12 books');
    expect(answer.isMoreForParents).toBe(true);
  });

  it('G3: a roll-up carries its words, its tone and its parts', () => {
    // eslint-disable-next-line local/wire-fixtures -- a contract test spells the wire shape out
    const part: GoalRollupPart = { tone: 'good', count: 4, label: 'on track' };
    // eslint-disable-next-line local/wire-fixtures -- a contract test spells the wire shape out
    const rollup: GoalRollup = {
      // eslint-disable-next-line local/wire-fixtures -- a contract test spells the wire shape out
      counts: { onTrack: 4, push: 0, behind: 0, over: 0, none: 0 },
      worst: 'on_track',
      label: '4 on track',
      tone: 'good',
      parts: [part],
      goalsOpen: 4,
      goalsDone: 1,
      paused: 0,
      gone: 0,
      // eslint-disable-next-line local/wire-fixtures -- a contract test spells the wire shape out
      byGoal: { paused: 0, gone: 0, done: 1, over: 0, behind: 0, push: 0, onTrack: 3, none: 0 },
    };
    expect(rollup.parts[0]).toEqual({ tone: 'good', count: 4, label: 'on track' });
    expect(rollup.label).toBe('4 on track');
    expect(rollup.tone).toBe('good');
  });

  it('G4: a sentence that holds a figure has a form in words', () => {
    const words: [
      GoalTrack['standingInWords'],
      GoalRunning['labelInWords'],
      GoalAsk['textInWords'],
      GoalPace['textInWords'],
    ] = ['A third of the way there', '', '', ''];
    for (const sentence of words) expect(typeof sentence).toBe('string');
  });

  it('G5: a goal is read by its series', async () => {
    const detail: GoalDetail = goalDetail();
    stubApi({ 'GET /goal-series/{id}': ({ path }) => ({ ...detail, id: Number(path['id']) }) });
    const answer = await api('GET /goal-series/{id}', { path: { id: 9 } });
    expect(answer.id).toBe(9);
  });

  it('G6: one goal record is not cut at twelve', () => {
    const marks = Array.from({ length: 53 }, () => goalMark());
    const detail = goalDetail({
      tracks: [goalTrack({ record: { marks } })],
    });
    expect(detail.tracks[0]?.record?.marks).toHaveLength(53);
  });

  it('G7: one goal series takes a span', async () => {
    type Query = NonNullable<Routes['GET /goal-series/{id}']['query']>;
    const spans: Record<NonNullable<Query['span']>, true> = { period: true, year: true, all: true };
    expect(Object.keys(spans)).toHaveLength(3);
    const asked: string[] = [];
    stubApi({
      'GET /goal-series/{id}': ({ query }) => {
        asked.push(query.get('span') ?? '');
        return goalDetail();
      },
    });
    for (const span of ['period', 'year', 'all'] as const) {
      await api('GET /goal-series/{id}', { path: { id: 9 }, query: { span } });
    }
    expect(asked).toEqual(['period', 'year', 'all']);
  });

  it('G8: no wire type says who sees a goal in this phase', async () => {
    const source = await import('@/lib/wire.ts?raw');
    expect(source.default).not.toContain('seenByLabel');
  });
});
