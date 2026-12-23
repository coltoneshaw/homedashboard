import type { CalendarFeed } from '@/lib/wire';

/**
Why a calendar cannot be added to, as the server says on its feed
(`writeBlock`, the wire line on #405).
*/
export type WriteBlock =
  | 'readOnlyGrant'
  | 'readOnlyCalendar'
  | 'notShown'
  | 'private'
  | 'notConnected';

/**
The reasons in the order they are said: what a parent can mend at Google
first, then what is set on the wall.
*/
const order: readonly WriteBlock[] = [
  'readOnlyGrant',
  'readOnlyCalendar',
  'notShown',
  'private',
  'notConnected',
];

function isBlock(value: unknown): value is WriteBlock {
  return order.includes(value as WriteBlock);
}

/**
Why this calendar cannot be added to, or nothing when it can be or the
server did not say.
*/
export function blockOf(feed: CalendarFeed): WriteBlock | undefined {
  if (!('writeBlock' in feed)) return undefined;
  return isBlock(feed.writeBlock) ? feed.writeBlock : undefined;
}

/**
Each reason the calendars give, once, in the order they are said.
*/
export function blocksOf(feeds: readonly CalendarFeed[]): WriteBlock[] {
  const given = new Set(feeds.filter((feed) => !feed.canWrite).map((feed) => blockOf(feed)));
  return order.filter((block) => given.has(block));
}
