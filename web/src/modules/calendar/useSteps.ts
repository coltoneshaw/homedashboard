import { createContext, use } from 'react';

/**
True inside the Calendar page's own board: its Day and This week tiles get
back, next and Today there, and nowhere else a board places them. The page
sets it; the Calendar's full screen sets it for its own tiles.
*/
export const StepsContext = createContext(false);

/**
Whether the tile being drawn gets back, next and Today.
*/
export function useHasSteps(): boolean {
  return use(StepsContext);
}
