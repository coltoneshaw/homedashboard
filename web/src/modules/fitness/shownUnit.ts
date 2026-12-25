import { createContext, useContext } from 'react';
import type { WeightUnit } from './fitnessSettings';

/**
The unit the weights under it are written in. A gallery preview has no
provider and writes pounds without asking the server.
*/
export const UnitContext = createContext<WeightUnit>('lb');

/**
The unit to write a weight in, from the nearest tile.
*/
export function useShownUnit(): WeightUnit {
  return useContext(UnitContext);
}
