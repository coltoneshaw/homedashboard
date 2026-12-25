import { createContext } from 'react';

/**
True inside a row a list already marks as a list item (FitList): the row
then does not mark itself again.
*/
export const InListItem = createContext(false);

/**
True for the one row a list shows shortened: it had room for none whole, so
the row keeps its label to two lines and leaves its detail out (FitList).
*/
export const IsRowShort = createContext(false);
