import { sampleChores, samplePrizes, sampleRewards } from '@/features/chores/choresFixtures';
import { pillars, sampleYear } from '@/features/goals/goalsFixtures';
import { sampleMeals } from '@/features/meals/mealsFixtures';
import { samplePeople } from '@/shared/ds';

/**
Sample content for the draft Admin area. Each list is replaced by its own
endpoints; where a wall screen already has sample data, Admin starts from it.
*/

/**
A profile as Admin edits it.
*/
export interface PersonRow {
  id: string;
  name: string;
  color: string;
  role: string;
  birthday: string;
  /**
  Empty when no PIN is set.
  */
  pin: string;
}

/**
A job on the chore list.
*/
export interface ChoreRow {
  id: string;
  title: string;
  personId: string;
  cadence: string;
  stars: number;
}

/**
Something stars can be spent on.
*/
export interface RewardRow {
  id: string;
  title: string;
  detail: string;
  cost: number;
  isOnWheel: boolean;
}

/**
A screen that has been let in, and the token it holds.
*/
export interface DeviceRow {
  id: string;
  name: string;
  kind: string;
  lastSeen: string;
  isRevoked: boolean;
}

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

/**
A dinner the family makes.
*/
export interface RecipeRow {
  id: string;
  title: string;
  personId: string;
  time: string;
  ahead: string;
}

/**
A calendar that feeds the wall.
*/
export interface CalendarRow {
  id: string;
  name: string;
  personId: string;
  shows: string;
}

/**
A message sent out when something happens.
*/
export interface WebhookRow {
  id: string;
  name: string;
  event: string;
  url: string;
  isOn: boolean;
}

/**
The words the family chose for the year.
*/
interface YearWords {
  word: string;
  statement: string;
  question: string;
  pillars: readonly [string, string, string];
}

/**
Everything Admin keeps while the app is open.
*/
export interface AdminState {
  people: readonly PersonRow[];
  chores: readonly ChoreRow[];
  rewards: readonly RewardRow[];
  devices: readonly DeviceRow[];
  tasks: readonly TaskRow[];
  recipes: readonly RecipeRow[];
  calendars: readonly CalendarRow[];
  webhooks: readonly WebhookRow[];
  year: YearWords;
  activeTheme: string;
}

const profiles: Readonly<Record<number, Pick<PersonRow, 'role' | 'birthday' | 'pin'>>> = {
  1: { role: 'Adult', birthday: 'March 9', pin: '2580' },
  2: { role: 'Adult', birthday: 'July 22', pin: '1379' },
  3: { role: 'Kid', birthday: 'May 2', pin: '' },
  4: { role: 'Kid', birthday: 'October 30', pin: '' },
};

const wheel: readonly string[] = samplePrizes;

export const startingAdmin: AdminState = {
  people: samplePeople.map((person) => ({
    id: String(person.id),
    name: person.name,
    color: person.color,
    role: profiles[person.id]?.role ?? 'Kid',
    birthday: profiles[person.id]?.birthday ?? '',
    pin: profiles[person.id]?.pin ?? '',
  })),
  chores: sampleChores.flatMap((person) => [
    ...person.weekly.map((job) => ({
      ...job,
      personId: String(person.id),
      cadence: 'Weekly',
    })),
    ...person.monthly.map((job) => ({
      ...job,
      personId: String(person.id),
      cadence: 'Monthly',
    })),
  ]),
  rewards: sampleRewards.map((reward) => ({
    ...reward,
    isOnWheel: wheel.includes(reward.title),
  })),
  devices: [
    { id: 'd-wall', name: 'Kitchen wall', kind: 'Wall', lastSeen: 'Just now', isRevoked: false },
    {
      id: 'd-laptop',
      name: 'Colton’s laptop',
      kind: 'Laptop',
      lastSeen: 'Today, 8:12 am',
      isRevoked: false,
    },
    {
      id: 'd-phone',
      name: 'Haley’s phone',
      kind: 'Phone',
      lastSeen: 'Yesterday',
      isRevoked: false,
    },
    { id: 'd-tablet', name: 'Old tablet', kind: 'Wall', lastSeen: 'October 3', isRevoked: true },
  ],
  tasks: [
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
  ],
  recipes: sampleMeals.flatMap((day, index) => {
    if (!('meal' in day) || !('photo' in day.meal)) return [];
    return {
      id: `m-${index}`,
      title: day.meal.title,
      personId: 'cook' in day.meal ? String(day.meal.cook.id) : '',
      time: day.meal.note,
      ahead: 'ahead' in day.meal ? day.meal.ahead : '',
    };
  }),
  calendars: [
    { id: 'c-family', name: 'Family', personId: '', shows: 'Everything' },
    { id: 'c-colton', name: 'Colton, work', personId: '1', shows: 'Busy only' },
    { id: 'c-haley', name: 'Haley, personal', personId: '2', shows: 'Everything' },
    { id: 'c-school', name: 'School', personId: '3', shows: 'Everything' },
    { id: 'c-surprise', name: 'Surprises', personId: '2', shows: 'Hidden' },
  ],
  webhooks: [
    {
      id: 'w-chore',
      name: 'Chore chime',
      event: 'A chore is done',
      url: 'https://n8n.home.example/webhook/chore-done',
      isOn: true,
    },
    {
      id: 'w-dinner',
      name: 'Dinner reminder',
      event: 'Dinner needs a head start',
      url: 'https://n8n.home.example/webhook/dinner-ahead',
      isOn: false,
    },
  ],
  year: {
    word: sampleYear.word,
    statement: sampleYear.statement,
    question: sampleYear.question,
    pillars: [...pillars],
  },
  activeTheme: 'everyday',
};

export const roles = ['Adult', 'Kid'] as const;
export const cadences = ['Weekly', 'Monthly'] as const;
export const deviceKinds = ['Wall', 'Laptop', 'Phone'] as const;
export const calendarShows = ['Everything', 'Busy only', 'Hidden'] as const;
export const webhookEvents = [
  'A chore is done',
  'A reward is bought',
  'Dinner needs a head start',
  'A goal is logged',
] as const;

/**
When each theme preset runs, by preset key.
*/
export const themeRuns: Readonly<Record<string, string>> = {
  everyday: 'All year',
  christmas: 'December 1 to January 1',
};

/**
Outside services the dashboard will read from. None is connected in this build.
*/
export const sampleIntegrations = [
  {
    name: 'Google Calendar',
    feeds: 'Everyone’s events on Today and Calendar.',
  },
  {
    name: 'Home Assistant',
    feeds: 'Lights, doors and temperature on House.',
  },
  {
    name: 'YNAB',
    feeds: 'How the month is going on Money, as percentages and words.',
  },
  {
    name: 'Strava',
    feeds: 'Runs and rides, logged to Physical goals.',
  },
  {
    name: 'Movie library',
    feeds: 'What is ready to watch and movie requests on Movies.',
  },
  {
    name: 'Recipes',
    feeds: 'Recipes, ingredients and steps on Meals.',
  },
] as const;
