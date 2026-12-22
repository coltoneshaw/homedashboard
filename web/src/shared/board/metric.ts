import type { TrendPoint } from '@/shared/ds';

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
  The figure and the words under it: "7" and "of 18 jobs", or "52%" and
  "of the limit used".
  */
  big: string;
  small: string;
  /**
  How it is going, in the publishing module's words, with a `Badge` tone.
  */
  status?: { tone: 'plain' | 'good' | 'attention' | 'urgent'; label: string };
  /**
  Where it stood before, oldest first, for a tile that charts it.
  */
  history?: readonly TrendPoint[];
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
}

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
