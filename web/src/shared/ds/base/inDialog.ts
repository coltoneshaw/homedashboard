import { createContext, useContext } from 'react';

const InDialog = createContext(false);

/**
Set by `Dialog` around what it holds, so a part inside it knows it is in a
dialog (a form pins its Save there and nowhere else).
*/
export const InDialogProvider = InDialog.Provider;

/**
Whether this part is drawn inside a `Dialog`.
*/
export function useIsInDialog(): boolean {
  return useContext(InDialog);
}
