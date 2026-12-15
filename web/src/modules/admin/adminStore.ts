import { createSampleStore } from '@/lib/sampleStore';
import { startingAdmin } from './adminFixtures';
import type { AdminState } from './adminFixtures';

const store = createSampleStore(startingAdmin);

/**
One part of what Admin's own sections keep, and a way to replace it. It
lasts while the app is open until the endpoints exist.
*/
export function useAdmin<Key extends keyof AdminState>(key: Key) {
  const value = store.useValue()[key];
  const set = (next: AdminState[Key]) => {
    store.change((previous) => ({ ...previous, [key]: next }));
  };
  return [value, set] as const;
}
