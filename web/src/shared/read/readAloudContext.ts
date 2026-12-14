import { createContext } from 'react';

export interface ReadAloud {
  /**
  True while a tap reads instead of acting.
  */
  on: boolean;
  /**
  False when this screen has no voice; the button is disabled.
  */
  available: boolean;
  toggle: () => void;
  turnOff: () => void;
}

export const ReadAloudContext = createContext<ReadAloud | null>(null);
