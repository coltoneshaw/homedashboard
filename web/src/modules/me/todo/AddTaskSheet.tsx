import type { SheetProperties } from '@/shared/board';
import { AddTaskDialog } from '../tasks/AddTaskDialog';

/**
The add-a-to-do box as a sheet; a subject is the person picked.
*/
export function AddTaskSheetView({ subject, onClose }: SheetProperties) {
  return (
    <AddTaskDialog opened {...(subject ? { personId: Number(subject) } : {})} onClose={onClose} />
  );
}
