import { useState } from 'react';
import { createSampleStore } from '@/lib/sampleStore';
import { type places, useStock } from './stockStore';

interface Picked {
  title: string;
  /**
  It came out of what is in the house, so taking it off the plan puts it back.
  */
  isFromStock: boolean;
  /**
  Where it was kept, so it goes back to the same place.
  */
  place?: (typeof places)[number];
}

const store = createSampleStore<Readonly<Record<string, Picked>>>({});

/**
Planning dinners on a screen: which day is being planned, what has been
picked for each day (shared by every screen), and the stock those picks come out of. Taking a stock
meal off the plan, or swapping it for another, puts it back in stock.
*/
export function useDinnerPlan() {
  const { stock: everything, add, take } = useStock();
  const stock = everything.filter((item) => item.isMeal);
  const [planning, setPlanning] = useState<string>();
  const planned = store.useValue();

  const release = () => {
    const current = planning === undefined ? undefined : planned[planning];
    if (current?.isFromStock) add(current.title, current.place);
  };

  return {
    stock,
    addStock: add,
    planning,
    planned,
    current: planning === undefined ? undefined : planned[planning]?.title,
    open: setPlanning,
    close: () => {
      setPlanning(undefined);
    },
    pick: (choice: { title: string; stockId?: string }) => {
      if (planning === undefined) return;
      release();
      const from = stock.find((item) => item.id === choice.stockId);
      if (from) take(from.id);
      store.change((previous) => ({
        ...previous,
        [planning]: {
          title: choice.title,
          isFromStock: from !== undefined,
          ...(from && { place: from.place }),
        },
      }));
      setPlanning(undefined);
    },
    clear: () => {
      if (planning === undefined) return;
      release();
      store.change((previous) =>
        Object.fromEntries(Object.entries(previous).filter(([date]) => date !== planning)),
      );
      setPlanning(undefined);
    },
  };
}
