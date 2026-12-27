import type { GoalPicked, OutputAsk } from '@/lib/wire';

/**
The spans a total can be added up over, in the order they are offered.
*/
const WINDOWS = ['today', 'week', 'month', 'year'] as const;

type OutputWindow = (typeof WINDOWS)[number];

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function pickedOf(value: unknown): GoalPicked | undefined {
  if (!isRecord(value)) return undefined;
  const picked: GoalPicked = {};
  for (const [field, chosen] of Object.entries(value)) {
    if (!Array.isArray(chosen)) continue;
    picked[field] = chosen.filter((each): each is string => typeof each === 'string');
  }
  return Object.keys(picked).length > 0 ? picked : undefined;
}

function isWindow(value: unknown): value is OutputWindow {
  return WINDOWS.some((window) => window === value);
}

/**
A tile's stored link to an output, read back: its key, what was picked, whose
it is and the span a total is added up over. Anything not understood is left
out, and a value with no key is no link at all (undefined), so a tile never
fails on its settings.
*/
export function parseAsk(stored: unknown): OutputAsk | undefined {
  if (!isRecord(stored) || typeof stored['key'] !== 'string' || stored['key'] === '') return;
  const picked = pickedOf(stored['picked']);
  const personId = stored['personId'];
  const window = stored['window'];
  return {
    key: stored['key'],
    ...(picked && { picked }),
    ...(typeof personId === 'number' &&
      Number.isSafeInteger(personId) &&
      personId > 0 && { personId }),
    ...(isWindow(window) && { window }),
    ...(stored['byDay'] === true && { byDay: true }),
  };
}
