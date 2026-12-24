import { useState } from 'react';
import { useIdle, useIdleSeconds } from '@/shared/board';

/**
How far a tile has been stepped from today, in its own unit: back and next
change it, Today and the wall going idle both set it back to zero, so a
moved tile is never left on another day for the next person.
*/
export function useStepped(): readonly [number, (to: number) => void] {
  const [steps, setSteps] = useState(0);
  useIdle(useIdleSeconds(), () => {
    setSteps(0);
  });
  return [steps, setSteps];
}
