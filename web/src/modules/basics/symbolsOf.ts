/**
The most symbols one stocks tile follows.
*/
export const MOST_SYMBOLS = 6;

/**
The symbols typed, tidied: upper case, no blanks, none twice, at most six.
*/
export function symbolsOf(typed: string): string[] {
  const seen = new Set<string>();
  for (const line of typed.split(/[\n,]/)) {
    const symbol = line.trim().toUpperCase();
    if (symbol !== '') seen.add(symbol);
  }
  return [...seen].slice(0, MOST_SYMBOLS);
}
