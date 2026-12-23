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
The film sheet's subject is a server film id when it is all digits. A sample
film's id is a word, such as "toy-story".
*/
export function serverFilmId(subject: string | undefined): number | undefined {
  return subject !== undefined && /^\d+$/.test(subject) ? Number(subject) : undefined;
}
