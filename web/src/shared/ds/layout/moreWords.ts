/**
What "+N more" says, in one place: the line on screen, the bare "+N" where
there is room for no more, and, with where they are left out ("Thu 24"), what
a screen reader hears.
*/
export function moreWords(
  count: number,
  where?: string,
): { shown: string; mark: string; said: string } {
  const said = `${String(count)} more`;
  return {
    shown: `+${said}`,
    mark: `+${String(count)}`,
    said: where ? `${said} on ${where}` : said,
  };
}
