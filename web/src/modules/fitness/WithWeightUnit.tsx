import type { ReactNode } from 'react';
import { useWeightUnit } from './fitnessSettings';
import { UnitContext } from './shownUnit';

/**
Reads the household's unit once for everything under it.
*/
export function WithWeightUnit({ children }: { children: ReactNode }) {
  const unit = useWeightUnit();
  return <UnitContext value={unit}>{children}</UnitContext>;
}
