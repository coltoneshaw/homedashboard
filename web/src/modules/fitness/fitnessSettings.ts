import { moduleSettings } from '@/shared/board';

/**
The unit a household weighs in.
*/
export type WeightUnit = 'lb' | 'kg';

/**
The unit said aloud: "pounds", "kilograms".
*/
export const heardUnit: Record<WeightUnit, string> = { lb: 'pounds', kg: 'kilograms' };

/**
What a parent chose for Fitness. A save replaces each key it sends and keeps
the rest.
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

/**
The barbell in one unit: 0 kept is its normal weight, shown as the number.
*/
function barbell(unit: WeightUnit, normal: number) {
  return {
    kind: 'amount',
    key: 'barTenth',
    label: 'Barbell weight',
    isShown: (settings: FitnessSettings) => settings.weightUnit === unit,
    min: 5,
    max: 60,
    step: 0.5,
    scale: 10,
    unit,
    normal,
  } as const;
}

const units = [
  { value: 'lb', label: 'Pounds' },
  { value: 'kg', label: 'Kilograms' },
] as const;

/**
The unit and the bar, as Admin asks them. A bar is read as the server reads
it: missing or not whole is the usual bar (0), and out of range comes back to
the least or the most, so Admin shows the bar the tiles draw.
*/
export const fitnessSettings = moduleSettings<FitnessSettings>('fitness', {
  // The Go copy: internal/fitness/settings.go, Settings.
  defaults: { weightUnit: 'lb', barTenth: 0 },
  fields: [
    { kind: 'select', key: 'weightUnit', label: 'Weight unit', options: units },
    barbell('lb', 45),
    barbell('kg', 20),
  ],
});

/**
The unit every weight on the screen is in. Any reader is sent it.
*/
export function useWeightUnit(): WeightUnit {
  return fitnessSettings.useSettings().weightUnit;
}
