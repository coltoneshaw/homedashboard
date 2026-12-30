import { ThingList } from '../lists/ThingList';
import type { ThingListWords } from '../lists/ThingList';

interface GroceryItem {
  id: string;
  name: string;
  /**
  "2 packs", or which meal it is for.
  */
  detail?: string;
  /**
  Where it usually comes from, shown as a pill: "Costco".
  */
  store?: string;
  isGot: boolean;
  /**
  The reader may take it off the list: the server says so.
  */
  canRemove?: boolean;
}

interface GroceryListProperties {
  items: readonly GroceryItem[];
  onToggle: (id: string, isGot: boolean) => void;
  /**
  Opens adding an item.
  */
  onAdd?: () => void;
  /**
  Takes an item off the list, for the rows that can be.
  */
  onRemove?: (id: string) => void;
  /**
  Takes the ticked items off the list. Left out for a reader who may not.
  */
  onClear?: () => void;
  /**
  Opens "Send to my phone". Left out when there is no address a phone can reach.
  */
  onSendToPhone?: () => void;
  /**
  Where the rest of the list is, for a list that does not fit: the "+N more" line leads there.
  */
  onOpen?: () => void;
  /**
  The list scrolls inside its tile and shows every row, for the screen that is the list's own.
  */
  isScrolling?: boolean;
  /**
  The tile grows with its rows and shows every one, for a screen that scrolls as a whole (a phone).
  */
  isGrowing?: boolean;
  /**
  Every name shows whole, for a pop-out.
  */
  isWhole?: boolean;
}

const words: ThingListWords = {
  label: 'Groceries',
  noun: 'groceries',
  left: (count) => `${count} to get`,
  none: 'All got',
  countLabel: 'groceries to get',
};

/**
The grocery list as one list. Each thing carries a pill for the store it
usually comes from, and says which meal it is for. Tapping a row ticks it off.
*/
export function GroceryList({ items, ...rest }: GroceryListProperties) {
  return (
    <ThingList
      words={words}
      items={items.map(({ isGot, store, ...item }) => ({
        ...item,
        isDone: isGot,
        ...(store && { tag: store }),
      }))}
      {...rest}
    />
  );
}
