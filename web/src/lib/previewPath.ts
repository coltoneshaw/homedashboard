const PREFIX = '/preview';

/*
The address a page is framed at in the theme editor: the page's own path under /preview. The
server frames only that address; the app draws the page as if it were opened at its own path.
*/
export function previewPath(path: string): string {
  return `${PREFIX}${path}`;
}

/*
The page's own path for an address under /preview, and the address itself for any other.
*/
export function pageOf(pathname: string): string {
  return pathname.startsWith(`${PREFIX}/`) ? pathname.slice(PREFIX.length) : pathname;
}
