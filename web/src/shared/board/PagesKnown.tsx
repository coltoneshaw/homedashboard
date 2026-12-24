import { useState, type ReactNode } from 'react';
import { useIsModulesKnown } from './useCanOpen';

/**
The shell's pages, once the server has said which are this reader's. Until
then, when the screen starts, a busy region and nothing else: no page a
reader may not open is drawn for a moment, and no page they may open reads
as Page not found first. It is not the wall's frame on purpose: a dock or a
clock would start reads only to call them off when the page comes, and a
read called off that way can leave the page marked busy. When the reader
changes later the page stays while their list is on its way (the dock
offers nothing meanwhile, and a page the list then takes away goes to
Today). A list that failed is the shell's to show (`isFailed` on the
registry).
*/
export function PagesKnown({ children }: { children: ReactNode }) {
  const isKnown = useIsModulesKnown();
  const [hasShown, setHasShown] = useState(false);
  if (isKnown && !hasShown) setHasShown(true);
  // Busy until the list answers: the layout guard waits on main:not([aria-busy]).
  return isKnown || hasShown ? (
    children
  ) : (
    <main aria-busy="true" aria-label="Loading" style={{ minHeight: '100vh' }} />
  );
}
