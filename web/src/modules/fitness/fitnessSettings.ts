import { useModuleSettings, useSaveModuleSettings } from '@/shared/board';

/**
What a parent chose for Fitness. The server keeps the whole object, so a save
sends all of it back.
*/
/**
The unit a household weighs in.
*/
export type WeightUnit = 'lb' | 'kg';

/**
The unit said aloud: "pounds", "kilograms".
*/
export const heardUnit: Record<WeightUnit, string> = { lb: 'pounds', kg: 'kilograms' };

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
What a parent saved, with pounds and the usual bar for anything missing or not
recognized.
*/
export function parseFitnessSettings(stored: unknown): FitnessSettings {
  const { weightUnit, barTenth } = (stored ?? {}) as Record<string, unknown>;
  const isBar =
    typeof barTenth === 'number' &&
    Number.isSafeInteger(barTenth) &&
    barTenth >= barLeast * TENTHS &&
    barTenth <= barMost * TENTHS;
  return { weightUnit: weightUnit === 'kg' ? 'kg' : 'lb', barTenth: isBar ? barTenth : 0 };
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
