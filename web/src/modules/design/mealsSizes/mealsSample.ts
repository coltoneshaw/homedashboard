import burgers from '@/shared/sample/pictures/burgers.svg';
import fajitas from '@/shared/sample/pictures/fajitas.svg';
import pastaBake from '@/shared/sample/pictures/pastaBake.svg';
import pizza from '@/shared/sample/pictures/pizza.svg';
import pulledPork from '@/shared/sample/pictures/pulledPork.svg';
import { samplePeople } from '@/shared/ds';

/**
A made-up week of dinners for Alex, Jo, Fi and Wren. It is Tuesday 22
December, 4:10 in the afternoon. Every tile on the sheet is worked out from
these lists, so the counts agree from tile to tile.
*/
export const today = 'Tuesday 22 December';

const [alex, jo] = samplePeople;

export interface Cook {
  name: string;
  color: string;
}

export interface Dinner {
  date: string;
  /**
  "Tue"
  */
  weekday: string;
  /**
  "22"
  */
  day: string;
  title?: string;
  /**
  The title cut down for a narrow column: "Pulled pork".
  */
  short?: string;
  photo?: string;
  sides?: readonly string[];
  cook?: Cook;
  /**
  One line on how long it takes or when to start.
  */
  note?: string;
  /**
  Something to do on an earlier day, and whether it is done.
  */
  ahead?: { note: string; isDone: boolean };
  isPast?: boolean;
  isToday?: boolean;
}

export const week: readonly Dinner[] = [
  {
    date: '2026-12-21',
    weekday: 'Mon',
    day: '21',
    title: 'Chicken fajitas',
    short: 'Fajitas',
    photo: fajitas,
    sides: ['rice', 'guacamole'],
    cook: jo,
    note: '30 minutes',
    isPast: true,
  },
  {
    date: '2026-12-22',
    weekday: 'Tue',
    day: '22',
    title: 'Crock pot pulled pork',
    short: 'Pulled pork',
    photo: pulledPork,
    sides: ['coleslaw', 'rolls'],
    cook: alex,
    note: 'Ready at 6',
    ahead: { note: 'In the pot by 9 am', isDone: true },
    isToday: true,
  },
  {
    date: '2026-12-23',
    weekday: 'Wed',
    day: '23',
    title: 'Pasta bake',
    short: 'Pasta bake',
    photo: pastaBake,
    sides: ['salad'],
    cook: jo,
    note: '45 minutes',
  },
  {
    date: '2026-12-24',
    weekday: 'Thu',
    day: '24',
    title: 'Pizza and a movie',
    short: 'Pizza',
    photo: pizza,
    note: 'Order by 5:30',
  },
  {
    date: '2026-12-25',
    weekday: 'Fri',
    day: '25',
    title: 'Roast chicken',
    short: 'Roast chicken',
    sides: ['potatoes', 'carrots'],
    cook: jo,
    note: 'In the oven at 4',
    ahead: { note: 'Thaw chicken Wed', isDone: false },
  },
  {
    date: '2026-12-26',
    weekday: 'Sat',
    day: '26',
    title: 'Burgers with friends',
    short: 'Burgers',
    photo: burgers,
    sides: ['corn', 'chips'],
    cook: alex,
    note: '40 minutes',
    ahead: { note: 'Buy buns', isDone: false },
  },
  { date: '2026-12-27', weekday: 'Sun', day: '27' },
];

export const tonight = week.find((dinner) => dinner.isToday) ?? week[1];
export const tomorrow = week[2];
export const ahead = week.filter((dinner) => !dinner.isPast);
export const unplanned = week.filter((dinner) => dinner.title === undefined);

/**
Tonight's evening, step by step, with the time each starts.
*/
export const tonightSteps = [
  { time: '9:00', text: 'Pork in the pot on low', isDone: true },
  { time: '5:00', text: 'Pull apart, stir in the sauce', isDone: false },
  { time: '5:40', text: 'Toss the coleslaw, warm the rolls', isDone: false },
  { time: '6:00', text: 'Dinner', isDone: false },
] as const;

export const nextStep = tonightSteps.find((step) => !step.isDone) ?? tonightSteps[0];

export type Store = "Trader Joe's" | 'Costco' | 'Anywhere';

export const stores: readonly Store[] = ["Trader Joe's", 'Costco', 'Anywhere'];

export interface GroceryItem {
  id: string;
  name: string;
  amount?: string;
  store: Store;
  /**
  The dinner's date it is for; left out for an everyday thing.
  */
  forDate?: string;
  isGot: boolean;
}

const groceries: readonly GroceryItem[] = [
  {
    id: 'g-slaw',
    name: 'Coleslaw mix',
    amount: '1 bag',
    store: "Trader Joe's",
    forDate: '2026-12-22',
    isGot: false,
  },
  {
    id: 'g-rolls',
    name: 'Rolls',
    amount: '8',
    store: 'Costco',
    forDate: '2026-12-22',
    isGot: false,
  },
  {
    id: 'g-salad',
    name: 'Salad kit',
    amount: '1',
    store: "Trader Joe's",
    forDate: '2026-12-23',
    isGot: false,
  },
  {
    id: 'g-lettuce',
    name: 'Lettuce',
    amount: '1 head',
    store: "Trader Joe's",
    forDate: '2026-12-26',
    isGot: false,
  },
  {
    id: 'g-corn',
    name: 'Corn',
    amount: '6 ears',
    store: "Trader Joe's",
    forDate: '2026-12-26',
    isGot: false,
  },
  {
    id: 'g-buns',
    name: 'Burger buns',
    amount: '2 packs',
    store: 'Costco',
    forDate: '2026-12-26',
    isGot: false,
  },
  { id: 'g-tp', name: 'Toilet paper', store: 'Costco', isGot: false },
  { id: 'g-milk', name: 'Milk', amount: '1 gallon', store: 'Anywhere', isGot: false },
  {
    id: 'g-peppers',
    name: 'Bell peppers',
    amount: '3',
    store: "Trader Joe's",
    forDate: '2026-12-21',
    isGot: true,
  },
  {
    id: 'g-pork',
    name: 'Pork shoulder',
    amount: '3 lb',
    store: "Trader Joe's",
    forDate: '2026-12-22',
    isGot: true,
  },
  {
    id: 'g-sauce',
    name: 'Pasta sauce',
    amount: '1 jar',
    store: 'Costco',
    forDate: '2026-12-23',
    isGot: true,
  },
  { id: 'g-eggs', name: 'Eggs', amount: '1 dozen', store: 'Anywhere', isGot: true },
];

export const toBuy = groceries.filter((item) => !item.isGot);
export const got = groceries.filter((item) => item.isGot);

export const toBuyAt = (store: Store) => toBuy.filter((item) => item.store === store);

/**
How many things a dinner still needs bought.
*/
export const toBuyFor = (date: string) => toBuy.filter((item) => item.forDate === date).length;

/**
"tonight", "Wed", or nothing for an everyday thing.
*/
export function forWhen(item: GroceryItem): string | undefined {
  if (item.forDate === undefined) return undefined;
  if (item.forDate === tonight?.date) return 'tonight';
  return week.find((dinner) => dinner.date === item.forDate)?.weekday;
}

/**
What tonight needs, and whether it is in the house.
*/
export const tonightNeeds = [
  { name: 'Pork shoulder', amount: '4 lb', isHave: true },
  { name: 'Barbecue sauce', amount: '1 cup', isHave: true },
  { name: 'Brown sugar', amount: '2 tbsp', isHave: true },
  { name: 'Onion', amount: '1', isHave: true },
  { name: 'Coleslaw mix', amount: '1 bag', isHave: false },
  { name: 'Rolls', amount: '8', isHave: false },
] as const;

export type Place = 'Freezer' | 'Fridge' | 'Pantry';

export interface StockItem {
  id: string;
  name: string;
  count: number;
  place: Place;
  /**
  A whole dinner, ready to heat.
  */
  isMeal: boolean;
  /**
  When it went in, for what keeps: "12 Oct".
  */
  since?: string;
  /**
  Whole weeks it has been in.
  */
  weeks?: number;
  /**
  Kept for a planned dinner: "for Fri".
  */
  keptFor?: string;
  /**
  The day it moves to the fridge to thaw for its dinner: "Wed".
  */
  thaw?: string;
}

const stock: readonly StockItem[] = [
  {
    id: 's-lasagna',
    name: 'Lasagna',
    count: 1,
    place: 'Freezer',
    isMeal: true,
    since: '12 Oct',
    weeks: 10,
  },
  {
    id: 's-chili',
    name: 'Chili',
    count: 2,
    place: 'Freezer',
    isMeal: true,
    since: '3 Nov',
    weeks: 7,
  },
  {
    id: 's-soup',
    name: 'Chicken soup',
    count: 1,
    place: 'Freezer',
    isMeal: true,
    since: '28 Nov',
    weeks: 3,
  },
  {
    id: 's-meatballs',
    name: 'Meatballs',
    count: 3,
    place: 'Freezer',
    isMeal: true,
    since: '8 Dec',
    weeks: 2,
  },
  {
    id: 's-chicken',
    name: 'Whole chicken',
    count: 1,
    place: 'Freezer',
    isMeal: false,
    keptFor: 'for Fri',
    thaw: 'Wed',
  },
  {
    id: 's-fajitas',
    name: 'Fajitas, left over',
    count: 1,
    place: 'Fridge',
    isMeal: true,
    since: 'Mon',
  },
  {
    id: 's-eggs',
    name: 'Eggs, dozen',
    count: 1,
    place: 'Fridge',
    isMeal: false,
    keptFor: 'use by 2 Jan',
  },
  { id: 's-broth', name: 'Chicken broth', count: 2, place: 'Pantry', isMeal: false },
  { id: 's-beans', name: 'Black beans', count: 3, place: 'Pantry', isMeal: false },
  {
    id: 's-penne',
    name: 'Penne',
    count: 2,
    place: 'Pantry',
    isMeal: false,
  },
];

/**
Dinners ready to heat, the one in longest first, the fridge's last.
*/
export const readyMeals = stock.filter((item) => item.isMeal);

export const mealsReady = readyMeals.reduce((sum, item) => sum + item.count, 0);

/**
A freezer dinner that has been in this long is the one to eat next.
*/
export const isOld = (item: StockItem) => (item.weeks ?? 0) >= 8;

export const oldest = readyMeals.find((item) => item.place === 'Freezer');

/**
Kept in the freezer for a planned dinner, with the day it comes out.
*/
export const thawing = stock.find((item) => item.thaw !== undefined);

export const stockIn = (place: Place) => stock.filter((item) => item.place === place);

export const places: readonly Place[] = ['Freezer', 'Fridge', 'Pantry'];
