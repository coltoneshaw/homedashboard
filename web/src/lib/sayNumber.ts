const WORDS = [
  'no',
  'one',
  'two',
  'three',
  'four',
  'five',
  'six',
  'seven',
  'eight',
  'nine',
  'ten',
  'eleven',
  'twelve',
];

/**
A count as a word a young child follows when it is short ("two", "no"), and as digits past twelve.
For the sentences reading mode says.
*/
export function sayCount(count: number): string {
  return WORDS[count] ?? String(count);
}

/**
"two jobs", "one job", "no jobs": a count and its noun, said.
*/
export function sayThings(count: number, one: string, many = `${one}s`): string {
  return `${sayCount(count)} ${count === 1 ? one : many}`;
}
