import { useState } from 'react';
import { useIdle, useIdleSeconds } from '@/shared/board';

/**
How many weeks the strip is stepped from this one. Earlier and Later change it, This week and the wall going idle set it back to zero, so the strip is never left on another week for the next person.
*/
export function useWeekStep(): readonly [number, (to: number) => void] {
  const [weeks, setWeeks] = useState(0);
  useIdle(useIdleSeconds(), () => {
    setWeeks(0);
  });
  return [weeks, setWeeks];
}
