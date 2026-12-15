import { createSampleStore } from '@/lib/sampleStore';

/**
A one-off to-do.
*/
export interface TaskRow {
  id: string;
  title: string;
  personId: string;
  due: string;
  isDone: boolean;
}

const tasks = createSampleStore<readonly TaskRow[]>([
  {
    id: 't-form',
    title: 'Sign the field trip form',
    personId: '2',
    due: 'Tuesday',
    isDone: false,
  },
  { id: 't-vet', title: 'Book the vet', personId: '1', due: 'This week', isDone: false },
  { id: 't-library', title: 'Return library books', personId: '3', due: 'Friday', isDone: false },
  {
    id: 't-card',
    title: 'Make a card for Grandma',
    personId: '4',
    due: 'Saturday',
    isDone: true,
  },
]);

/**
One-off to-dos as Admin edits them, until the Tasks endpoints exist.
*/
export function useTaskRows() {
  return [tasks.useValue(), tasks.set] as const;
}
