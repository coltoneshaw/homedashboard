import { useModuleSettings, useSaveModuleSettings } from '@/shared/board';

/**
What a parent chose for Fitness. The server keeps the whole object, so a save
sends all of it back.
*/
export interface FitnessSettings {
  /**
  The unit every kept weight is in. Changing it converts nothing.
  */
  weightUnit: 'lb' | 'kg';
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
