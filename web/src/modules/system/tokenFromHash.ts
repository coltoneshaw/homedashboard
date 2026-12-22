/**
The token out of an address's hash: decoded once if it can be, then only
`A-Z a-z 0-9 _ -` kept. A chat app or a terminal adds a dot, a quote, a
space or a line break; none of that is part of the code.
*/
export function tokenFromHash(hash: string): string {
  let raw = hash.replace(/^#/, '');
  try {
    raw = decodeURIComponent(raw);
  } catch {
    // Not valid percent-encoding: keep it as it came.
  }
  return raw.replaceAll(/[^A-Za-z0-9_-]/g, '');
}
