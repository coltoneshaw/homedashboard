function ago(count: number, word: string): string {
  return `${count} ${word}${count === 1 ? '' : 's'} ago`;
}

/**
How long ago something was read, in a few words: "just now", "2 hours ago".
*/
export function ageWords(milliseconds: number): string {
  const minutes = Math.floor(milliseconds / 60_000);
  if (minutes < 1) return 'just now';
  if (minutes < 60) return ago(minutes, 'minute');
  const hours = Math.floor(minutes / 60);
  return hours < 24 ? ago(hours, 'hour') : ago(Math.floor(hours / 24), 'day');
}
