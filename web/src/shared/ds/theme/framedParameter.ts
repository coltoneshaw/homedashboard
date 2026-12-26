/**
A value from this screen's own address, but only when the screen is inside a
frame. Used for the theme editor's preview (`?trial=`, `?scheme=`): a screen
opened on its own, such as the wall, ignores them, so a typed address cannot
change its theme.
*/
export function framedParameter(name: string): string | null {
  // eslint-disable-next-line unicorn/prefer-global-this -- globalThis has no Window type to compare with top
  return top === self ? null : new URLSearchParams(location.search).get(name);
}
