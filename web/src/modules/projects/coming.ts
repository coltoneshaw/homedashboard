/**
The project a Coming tile shows: its board's key, which is how the tile finds
the project's guests.
*/
export interface ComingSettings {
  boardKey: string;
}

/**
A Coming tile's settings from what the board kept. Never throws: a setting
that is not a short string is no project.
*/
export function parseComing(raw: unknown): ComingSettings {
  const kept = typeof raw === 'object' && raw !== null && 'boardKey' in raw ? raw.boardKey : '';
  return { boardKey: typeof kept === 'string' && kept.length <= 100 ? kept : '' };
}
