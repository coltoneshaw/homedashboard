import { samplePeople } from '@/shared/ds';

/**
Sample content for the draft Chores screen. It is replaced by the Chores endpoints.
*/

const [colton, haley, philip, winston] = samplePeople;

export const sampleChores = [
  {
    ...colton,
    weekly: [
      { id: 'cc-trash', title: 'Bins to the curb', stars: 1 },
      { id: 'cc-lawn', title: 'Shovel the walk', stars: 2 },
      { id: 'cc-laundry', title: 'Fold the laundry', stars: 1 },
    ],
    monthly: [
      { id: 'cc-filter', title: 'Change the furnace filter', stars: 3 },
      { id: 'cc-car', title: 'Clean out the car', stars: 3 },
    ],
  },
  {
    ...haley,
    weekly: [
      { id: 'hc-plants', title: 'Water the plants', stars: 1 },
      { id: 'hc-bath', title: 'Clean the bathrooms', stars: 2 },
      { id: 'hc-sheets', title: 'Change the sheets', stars: 1 },
    ],
    monthly: [{ id: 'hc-fridge', title: 'Clear out the fridge', stars: 3 }],
  },
  {
    ...philip,
    weekly: [
      { id: 'pc-dogs', title: 'Feed the dogs', stars: 1 },
      { id: 'pc-room', title: 'Tidy my room', stars: 1 },
      { id: 'pc-dish', title: 'Load the dishwasher', stars: 1 },
      { id: 'pc-vac', title: 'Vacuum the stairs', stars: 2 },
    ],
    monthly: [{ id: 'pc-toys', title: 'Sort the toy bins', stars: 3 }],
  },
  {
    ...winston,
    weekly: [
      { id: 'wc-table', title: 'Set the table', stars: 1 },
      { id: 'wc-room', title: 'Tidy my room', stars: 1 },
      { id: 'wc-shoes', title: 'Shoes on the rack', stars: 1 },
    ],
    monthly: [{ id: 'wc-books', title: 'Tidy the bookshelf', stars: 3 }],
  },
] as const;

export const sampleChoresDone: Readonly<Record<string, boolean>> = {
  'cc-trash': true,
  'hc-plants': true,
  'hc-sheets': true,
  'pc-dogs': true,
  'pc-room': true,
  'pc-vac': true,
  'wc-table': true,
};

export const sampleRewards = [
  { id: 'r-movie', title: 'Pick the movie', detail: 'Friday night, you choose', cost: 6 },
  { id: 'r-late', title: 'Stay up 30 minutes late', detail: 'One night', cost: 8 },
  { id: 'r-spin', title: 'Spin the wheel', detail: 'One spin a week', cost: 12 },
  { id: 'r-ice', title: 'Ice cream trip', detail: 'Everyone goes', cost: 15 },
] as const;

export const samplePrizes = [
  'Pick the movie',
  'Ice cream trip',
  'Pancake dinner',
  'Stay up late',
  'Game night',
  'Park trip',
  'Pizza choice',
  'Fort night',
] as const;

/**
Jobs nobody owns: whoever does one gets its stars.
*/
export const sampleGrabs = [
  { id: 'g-bins', title: 'Take out the bins', stars: 2, due: 'Due yesterday', isOverdue: true },
  { id: 'g-dish', title: 'Empty the dishwasher', stars: 1, due: 'Due today' },
  { id: 'g-mail', title: 'Bring in the mail', stars: 1, due: 'By Thursday' },
] as const;
