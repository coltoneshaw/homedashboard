/**
A key of the weight pad.
*/
export type PadKey = '0' | '1' | '2' | '3' | '4' | '5' | '6' | '7' | '8' | '9' | '.';

/**
The most a weight can be, in tenths: 9999.9.
*/
const most = 99_999;

/**
The typed weight after a key: one point at most, one place after it, and no
more than four digits before it.
*/
export function padPressed(draft: string, key: PadKey): string {
  if (key === '.') {
    if (draft.includes('.')) return draft;
    return draft === '' ? '0.' : `${draft}.`;
  }
  const [whole = '', part] = draft.split('.', 2);
  if (part !== undefined) return part.length > 0 ? draft : `${draft}${key}`;
  if (whole === '0') return key;
  return whole.length >= 4 ? draft : `${draft}${key}`;
}

/**
The typed weight in tenths, or undefined when nothing usable is typed.
*/
export function tenthsOfDraft(draft: string): number | undefined {
  if (!/^\d+(\.\d?)?$/.test(draft)) return undefined;
  const tenths = Math.round(Number(draft) * 10);
  return tenths <= most ? tenths : undefined;
}
