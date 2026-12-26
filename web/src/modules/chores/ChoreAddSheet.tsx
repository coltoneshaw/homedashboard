import type { SheetProperties } from '@/shared/board';
import { AddJobDialog } from './parts/AddJobDialog';

/**
The add-a-chore box as a sheet, for the dock's Add.
*/
export function ChoreAddSheet({ onClose }: SheetProperties) {
  return <AddJobDialog opened onClose={onClose} />;
}
