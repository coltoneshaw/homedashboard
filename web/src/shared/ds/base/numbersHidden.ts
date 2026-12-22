import { createContext, useContext } from 'react';

/**
Whether the screen is hiding its numbers. The shell fills it from the eye at
the top of the wall; outside a wall screen nothing is hidden. It is how a
screen looks, not a protection: the numbers are still in the browser.
*/
export const NumbersHiddenContext = createContext(false);

/**
Whether the numbers on this screen are hidden, for a drawing that keeps its
shape with no numbers on it. A figure in words is a `Figure`, which asks for itself.
*/
export function useIsNumbersHidden(): boolean {
  return useContext(NumbersHiddenContext);
}
