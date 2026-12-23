/**
The household's clock for every spec: a school morning, Monday 14 December
2026 at 07:30 in the sample zone. The seed runs at it too, so "today" in the
data is the day the server believes in. A second server on the same database
stands at 19:30 the same day, for the Today journey's evening; it is the only
reason there are two.
*/
export const MORNING = '2026-12-14T07:30:00-06:00';
export const EVENING = '2026-12-14T19:30:00-06:00';

/**
How far the evening server's port is from the main one. Not the next port:
with WORKER set, every worker's browser test is on 9400 + N, so main + 1 is
the next worker's main port.
*/
export const EVENING_OFFSET = 100;

/**
The address of the evening server: the main port plus EVENING_OFFSET.
*/
export function eveningAddress(address: string) {
  const at = address.lastIndexOf(':');
  return `${address.slice(0, at)}:${Number(address.slice(at + 1)) + EVENING_OFFSET}`;
}

export const mainAddress = process.env['E2E_ADDR'] ?? '127.0.0.1:8180';
export const eveningURL = `http://${eveningAddress(mainAddress)}`;
