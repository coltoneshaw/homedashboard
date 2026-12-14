import { useContext } from 'react';
import { type ReadAloud, ReadAloudContext } from './readAloudContext';

/**
Whether Read to me is on, and the switch. A component rarely needs this: it
sets `data-say` where it has a better sentence than its own text, and the
provider does the rest.
*/
export function useReadAloud(): ReadAloud {
  const value = useContext(ReadAloudContext);
  if (value === null) throw new Error('useReadAloud needs a ReadAloudProvider above it');
  return value;
}
