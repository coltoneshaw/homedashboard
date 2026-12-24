import { useState, type ReactNode } from 'react';
import { Notice } from '@/shared/ds';
import { Screen } from './Screen';
import { useIsModulesKnown } from './useCanOpen';

/**
The shell's pages, once the server has said which are this reader's. Until
then, when the screen starts, the wall's frame with nothing in it: no page
a reader may not open is drawn for a moment, and no page they may open
reads as Page not found first. When the reader changes later the page
stays while their list is on its way (the dock offers nothing meanwhile,
and a page the list then takes away goes to Today). A list that failed is
the shell's to show (`isFailed` on the registry).
*/
export function PagesKnown({ children }: { children: ReactNode }) {
  const isKnown = useIsModulesKnown();
  const [hasShown, setHasShown] = useState(false);
  if (isKnown && !hasShown) setHasShown(true);
  if (!isKnown && !hasShown) {
    return (
      <Screen active="" header={null}>
        <Notice kind="loading" title="Loading" />
      </Screen>
    );
  }
  return children;
}
