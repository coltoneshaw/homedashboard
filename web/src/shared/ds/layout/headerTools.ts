import { createContext, use } from 'react';
import type { ReactNode } from 'react';

/**
What belongs at the top of every wall screen whatever the screen is: the
shell gives it to WallScreen once, and whichever header the screen uses
draws it. `status` stays in the row at every width (the sound pill, PIN and lock); `tools`
are the controls, which fold under More when the row is narrow.
*/
export interface ShellHeader {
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
