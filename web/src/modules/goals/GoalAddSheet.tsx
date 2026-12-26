import type { SheetProperties } from '@/shared/board';
import { GoalFormDialog } from './forms/GoalFormDialog';

/**
The add-a-goal form as a sheet, for the dock's Add.
*/
export function GoalAddSheet({ onClose }: SheetProperties) {
  return <GoalFormDialog isOpen onClose={onClose} />;
}
