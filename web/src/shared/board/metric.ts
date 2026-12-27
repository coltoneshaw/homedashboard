import type { Day } from '@/lib/dates';
import type { NumberUnit, TrendPoint } from '@/shared/ds';

/**
Where a published number stands now, ready to draw. The module that
publishes it says it in its own words; a tile only draws what it is given.
*/
export interface MetricReading {
  /**
  How far along, 0 to 100.
  */
  percent: number;
  /**
  The number itself, what it is out of if anything, its unit and the words
  after it. Every tile writes them with `writeNumber`, so "7" and "of 18
  jobs", or "52%" and "of the limit used", read the same everywhere.
  */
  value: number;
  of?: number;
  unit: NumberUnit;
  words?: string;
  /**
  How it is going, in the publishing module's words, with a `Badge` tone.
  */
  status?: { tone: 'plain' | 'good' | 'attention' | 'urgent'; label: string };
  /**
  Where it stood before, oldest first, for a tile that charts it.
  */
  history?: readonly TrendPoint[];
  /**
  The number on each day of the span, oldest first, when it was asked day by
  day: from the span's first day to today, a day with nothing as 0. They add up
  to the value.
  */
  days?: readonly MetricDay[];
}

/**
The number on one day.
*/
export interface MetricDay {
  on: Day;
  value: number;
}

/**
A number a module keeps that something else can follow instead of being
kept up by hand: a savings pot, a budget category. A tile that follows one
draws its reading.
*/
export interface Metric {
  id: string;
  /**
  What it is called where it lives: "Groceries budget".
  */
  name: string;
  /**
  Where it lives, as a parent reads it: "Money".
  */
  group: string;
  /**
  The publishing module's own word for what sort of number it is: 'pot',
  'limit'. A `follow` field may offer only some kinds.
  */
  kind: string;
  reading: MetricReading;
  /**
  How the number stands, when it is not simply fine: nothing read yet
  ("Nothing yet", never a 0), an old reading because the outside system is
  not answering (with when it was read, in milliseconds), or part of what was
  picked has gone. Left out, it is fine. A number that could not be read or
  is not there for this reader is not sent at all: `useFollowed` says which.
  */
  standing?: MetricStanding;
}

/**
A number that was sent but is not simply fine.
*/
export type MetricStanding = { is: 'empty' } | { is: 'stale'; asOf: number } | { is: 'partial' };

/**
Where a module's numbers come from: its server, asked as whoever is at the
screen. The server leaves out what that reader may not see
(`docs/visibility.md`), so every number that arrives can be offered and
shown, on any board. The key starts with the module's id, so a change the
module tells of reads them again.
*/
export interface MetricSource {
  queryKey: readonly unknown[];
  read: () => Promise<readonly Metric[]>;
}
