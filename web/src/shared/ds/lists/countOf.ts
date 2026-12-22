/**
A count with its noun, in the right number: "1 transaction", "3 transactions".
Give the plural when adding an s is wrong: countOf(2, 'person', 'people').
*/
export function countOf(count: number, noun: string, plural = `${noun}s`): string {
  return `${count} ${count === 1 ? noun : plural}`;
}
