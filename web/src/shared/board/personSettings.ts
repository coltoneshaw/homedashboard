/**
The settings of a tile that shows one person: their id, or -1 when none was kept, so a widget's `parse` never throws.
*/
export function parsePersonSettings(raw: unknown): { personId: number } {
  return {
    personId:
      typeof raw === 'object' &&
      raw !== null &&
      'personId' in raw &&
      typeof raw.personId === 'number'
        ? raw.personId
        : -1,
  };
}
