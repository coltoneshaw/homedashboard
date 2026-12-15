import { createContext, use } from 'react';
import type { ReactNode } from 'react';

/**
Controls that belong at the top of every wall screen whatever the screen is:
the shell gives them to WallScreen once, and whichever header the screen
uses draws them at its far end.
*/
export const HeaderTools = createContext<ReactNode>(undefined);

/**
The shell's controls, for a header to draw.
*/
export function useHeaderTools(): ReactNode {
  return use(HeaderTools);
}
