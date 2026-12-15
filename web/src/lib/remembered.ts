/**
Something small this browser keeps between visits, so a screen can start as
it was last seen while the server is still answering. It is a hint, never
the record: a browser that will not keep anything simply forgets.
*/
export function remembered(key: string): string | undefined {
  try {
    return localStorage.getItem(key) ?? undefined;
  } catch {
    return undefined;
  }
}

/**
Keeps a value for the next visit.
*/
export function remember(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    // Private windows and full disks refuse; there is nothing to do about it.
  }
}
