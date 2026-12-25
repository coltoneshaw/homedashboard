import { useModuleSettings, useSaveModuleSettings } from '@/shared/board';

/**
The unit a household weighs in.
*/
export type WeightUnit = 'lb' | 'kg';

/**
The unit said aloud: "pounds", "kilograms".
*/
export const heardUnit: Record<WeightUnit, string> = { lb: 'pounds', kg: 'kilograms' };

/**
What a parent chose for Fitness. The server keeps the whole object, so a save
sends all of it back.
*/
export interface FitnessSettings {
  /**
  The unit every kept weight is in. Changing it converts nothing.
  */
  weightUnit: WeightUnit;
  /**
  The bar's weight in tenths of the unit, 5 to 60 in the unit; 0 is the usual
  bar for the unit (45 lb, 20 kg).
  */
  barTenth: number;
}

export const barLeast = 5;
export const barMost = 60;
const TENTHS = 10;

/**
What a parent saved, read as the server reads it: pounds for a unit not
recognized, the usual bar (0) for a bar missing or not a whole number, and a
bar out of range brought back to the least or the most, so Admin shows the bar
the tiles draw.
*/
function parseFitnessSettings(stored: unknown): FitnessSettings {
  const { weightUnit, barTenth } = (stored ?? {}) as Record<string, unknown>;
  const isWhole = typeof barTenth === 'number' && Number.isSafeInteger(barTenth);
  const bar =
    !isWhole || barTenth === 0
      ? 0
      : Math.min(Math.max(barTenth, barLeast * TENTHS), barMost * TENTHS);
  return { weightUnit: weightUnit === 'kg' ? 'kg' : 'lb', barTenth: bar };
}

export function useFitnessSettings(): FitnessSettings {
  return useModuleSettings('fitness', parseFitnessSettings);
}

export function useSaveFitnessSettings() {
  return useSaveModuleSettings<FitnessSettings>('fitness');
}

/**
The unit every weight on the screen is in. Any reader is sent it.
*/
export function useWeightUnit(): WeightUnit {
  return useFitnessSettings().weightUnit;
}
