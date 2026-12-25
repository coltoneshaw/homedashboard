import { createContext, useContext } from 'react';
import type { ReactNode } from 'react';
import { useWeightUnit } from './fitnessSettings';
import type { WeightUnit } from './fitnessSettings';

/**
The unit the weights under it are written in. A gallery preview has no
provider and writes pounds without asking the server.
*/
const UnitContext = createContext<WeightUnit>('lb');

/**
The unit to write a weight in, from the nearest tile.
*/
export function useShownUnit(): WeightUnit {
  return useContext(UnitContext);
}

/**
Reads the household's unit once for everything under it.
*/
export function WithWeightUnit({ children }: { children: ReactNode }) {
  const unit = useWeightUnit();
  return <UnitContext value={unit}>{children}</UnitContext>;
}
