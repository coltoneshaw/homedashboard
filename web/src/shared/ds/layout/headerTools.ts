import { createContext, use } from 'react';
import type { ReactNode } from 'react';

/**
What belongs at the top of every wall screen whatever the screen is: the
shell gives it to WallScreen once, and whichever header the screen uses
draws it. `says` never folds (the bell, an old page). `status` (PIN and lock)
folds under More with the page's actions; `spare` (the sound pill) goes there
last, when even alone it would leave the title less than its room. `tools`
are the controls, which fold under More when the row is narrow.
*/
export interface ShellHeader {
  says?: ReactNode;
  spare?: ReactNode;
  status?: ReactNode;
  tools?: ReactNode;
}

export const HeaderTools = createContext<ShellHeader>({});

/**
The shell's part of the header, for a header to draw.
*/
export function useHeaderTools(): ShellHeader {
  return use(HeaderTools);
}
