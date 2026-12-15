import type { ComponentType } from 'react';

export interface SheetProperties {
  /**
  What to show, such as a goal's id. Undefined while the sheet is closed.
  */
  subject: string | undefined;
  onClose: () => void;
}

/**
A full-screen view a module offers, opened by id from any tile on any board.
It stays mounted and shows itself when it has a subject.
*/
export interface Sheet {
  /**
  "module.name": `goals.goal`.
  */
  id: string;
  Component: ComponentType<SheetProperties>;
}

/**
Declares a sheet.
*/
export function defineSheet(sheet: Sheet): Sheet {
  return sheet;
}
