/**
The feeds a news tile can show, with the words a parent picks from.
*/
export const newsSources = [
  { value: '', label: 'Top stories' },
  { value: 'local', label: 'Local' },
  { value: 'world', label: 'World' },
  { value: 'science', label: 'Science' },
  { value: 'sport', label: 'Sport' },
] as const;

/**
The words for a feed, or the feed itself when it is not one of ours.
*/
export const sourceName = (source: string) =>
  newsSources.find((each) => each.value === source)?.label ?? source;

/**
How long ago, in the words the design uses: "12 min ago", "3 hr ago".
*/
export function ageOf(publishedAt: string | undefined, now: number): string {
  if (!publishedAt) return '';
  const minutes = Math.max(0, Math.round((now - Date.parse(publishedAt)) / 60_000));
  if (Number.isNaN(minutes)) return '';
  if (minutes < 60) return `${Math.max(minutes, 1)} min ago`;
  const hours = Math.round(minutes / 60);
  return hours < 24 ? `${hours} hr ago` : `${Math.round(hours / 24)} d ago`;
}
