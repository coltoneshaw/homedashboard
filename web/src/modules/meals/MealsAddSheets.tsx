import { useNow } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { GroceryAdder } from './GroceryAdder';
import { PlanPicker } from './PlanPicker';

/**
The grocery list's add box as a sheet, for the dock's Add.
*/
export function GroceryAddSheet({ onClose }: SheetProperties) {
  return <GroceryAdder opened onClose={onClose} />;
}

/**
Tonight's dinner picker as a sheet, for the dock's Add.
*/
export function DinnerAddSheet({ onClose }: SheetProperties) {
  const { today } = useNow();
  return <PlanPicker date={today} today={today} onClose={onClose} />;
}
