import { samplePeople } from '@/shared/ds';

/**
Sample content for the draft Today screen. It is replaced by the Today endpoint.
*/

const [colton, haley, philip, winston] = samplePeople;

export const sampleCards = [
  {
    ...colton,
    todos: [
      { id: 'c-move', title: 'Move for 30 minutes' },
      { id: 'c-pickup', title: 'School pickup at 3:00' },
    ],
    goal: { text: 'Move 3 times a week · 1 done', total: 3, filled: 1 },
  },
  {
    ...haley,
    todos: [
      { id: 'h-run', title: 'Run, 3 miles' },
      { id: 'h-forms', title: 'Sign the school forms' },
    ],
    goal: { text: 'Half marathon · week 2 of 13', total: 13, filled: 1 },
  },
  {
    ...philip,
    todos: [
      { id: 'p-bed', title: 'Make my bed' },
      { id: 'p-dogs', title: 'Feed the dogs' },
      { id: 'p-read', title: 'Read for 20 minutes' },
    ],
    goal: { text: 'Read 20 books · 12 done', total: 20, filled: 12 },
  },
  {
    ...winston,
    todos: [
      { id: 'w-bed', title: 'Make my bed' },
      { id: 'w-table', title: 'Set the table' },
      { id: 'w-read', title: 'Read for 20 minutes' },
      { id: 'w-shoes', title: 'Shoes on the rack' },
      { id: 'w-bag', title: 'Pack my school bag' },
    ],
    goal: { text: 'Ride a bike without help · step 2 of 4', total: 4, filled: 1 },
  },
] as const;

export const sampleGrabs = [
  { id: 'g-bins', title: 'Take out the bins', stars: 2, due: 'Due yesterday', isOverdue: true },
  { id: 'g-dish', title: 'Empty the dishwasher', stars: 1, due: 'Due today' },
  { id: 'g-mail', title: 'Bring in the mail', stars: 1, due: 'By Thursday' },
] as const;

export const sampleDone: Readonly<Record<string, boolean>> = { 'p-bed': true, 'w-bed': true };
