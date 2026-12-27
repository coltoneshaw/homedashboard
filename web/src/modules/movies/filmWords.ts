import type { Film } from '@/lib/wire';

/**
The words for who a film is for. The server decides which; this only says it.
*/
export const ageWords = {
  everyone: 'For everyone',
  sevenUp: '7 and up',
  grownUps: 'Grown-ups',
} as const satisfies Record<Film['age'], string>;

const MINUTES_IN_HOUR = 60;

/**
A running time as "1 hr 32 min".
*/
export function runtimeWords(minutes: number): string {
  const hours = Math.floor(minutes / MINUTES_IN_HOUR);
  const rest = minutes % MINUTES_IN_HOUR;
  if (hours === 0) return `${rest} min`;
  return rest === 0 ? `${hours} hr` : `${hours} hr ${rest} min`;
}

/**
Who a film is for and how long it runs: "7 and up · 1 hr 32 min".
*/
export function filmLine(film: Pick<Film, 'age' | 'runtimeMin'>): string {
  return film.runtimeMin
    ? `${ageWords[film.age]} · ${runtimeWords(film.runtimeMin)}`
    : ageWords[film.age];
}

/**
The year a film came out, when the server knows it.
*/
export function yearOf(film: Pick<Film, 'releaseDate'>): string | undefined {
  return film.releaseDate?.slice(0, 4);
}

/**
The film sheet's subject is a server film id when it is all digits.
*/
export function serverFilmId(subject: string | undefined): number | undefined {
  return subject !== undefined && /^\d+$/.test(subject) ? Number(subject) : undefined;
}
