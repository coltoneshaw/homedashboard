import { createContext } from 'react';

/**
True inside a row a list already marks as a list item (FitList): the row
then does not mark itself again.
*/
export const InListItem = createContext(false);
