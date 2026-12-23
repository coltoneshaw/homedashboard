import burgers from '@/shared/sample/pictures/burgers.svg';
import fajitas from '@/shared/sample/pictures/fajitas.svg';
import pastaBake from '@/shared/sample/pictures/pastaBake.svg';
import pizza from '@/shared/sample/pictures/pizza.svg';
import pulledPork from '@/shared/sample/pictures/pulledPork.svg';
import { samplePeople } from '@/shared/ds';
import { inWeekOf } from '@/shared/sample/sampleWeek';
import { addDays } from '@/lib/dates';
import type { Day } from '@/lib/dates';

const [alex, jo] = samplePeople;

/**
A week of dinners, with drawn pictures standing in until recipes carry their own.
*/
const writtenMeals = [
  {
    date: '2026-12-14',
    day: 'Mon 14',
    meal: {
      title: 'Chicken fajitas',
      photo: fajitas,
      sides: ['rice', 'guacamole'],
      cook: jo,
      note: '30 minutes',
      serveTime: '17:30',
      facts: ['30 minutes', 'Serves 4'],
    },
  },
  {
    date: '2026-12-15',
    day: 'Tue 15',
    meal: {
      title: 'Crock pot pulled pork',
      photo: pulledPork,
      sides: ['coleslaw', 'rolls'],
      cook: alex,
      note: '8 hours, hands off',
      facts: ['8 hours, hands off', 'Serves 6', 'Leftovers for Thursday'],
      serveTime: '18:00',
      prep: [{ note: 'Start', atTime: '09:00' }],
    },
  },
  {
    date: '2026-12-16',
    day: 'Wed 16',
    meal: {
      title: 'Pasta bake',
      photo: pastaBake,
      sides: ['salad'],
      cook: jo,
      note: '45 minutes',
      serveTime: '18:30',
    },
  },
  {
    date: '2026-12-17',
    day: 'Thu 17',
    meal: { title: 'Leftovers', note: 'Nothing to cook' },
  },
  {
    date: '2026-12-18',
    day: 'Fri 18',
    meal: { title: 'Pizza and a movie', photo: pizza, note: 'Order by 5:30' },
  },
  {
    date: '2026-12-19',
    day: 'Sat 19',
    meal: {
      title: 'Burgers with friends',
      photo: burgers,
      sides: ['corn', 'chips'],
      cook: alex,
      note: '40 minutes',
      serveTime: '18:00',
    },
  },
  { date: '2026-12-20', day: 'Sun 20' },
] as const;

/**
The dinners as the week that holds `today`: each with its day and whether
it is today, so "tonight" is always the one the week list gives for today.
*/
export function mealWeekFor(today: Day) {
  return writtenMeals.map((slot) => {
    const date = inWeekOf(slot.date, today);
    const weekday = slot.day.split(' ', 1)[0];
    return { ...slot, date, day: `${weekday} ${Number(date.slice(8))}`, isToday: date === today };
  });
}

/**
Seven dinners from tonight, tonight first, the rolling week the Calendar
uses. The sample week repeats, so a day next week has this week's dinner;
`recipeDate` is the day in this week its recipe is kept under.
*/
export function mealDaysFrom(today: Day) {
  return mealWeekFor(today)
    .map((slot) => {
      const date = slot.date < today ? addDays(slot.date, 7) : slot.date;
      const weekday = slot.day.split(' ', 1)[0];
      return { ...slot, date, recipeDate: slot.date, day: `${weekday} ${Number(date.slice(8))}` };
    })
    .toSorted((one, other) => one.date.localeCompare(other.date));
}

/**
The dinners with their days left as written, for what needs only the
shape of the week.
*/
export const sampleMeals = writtenMeals;

export const sampleFreezer = [
  { id: 'f-chili', name: 'Chili', count: 2 },
  { id: 'f-soup', name: 'Chicken soup', count: 1 },
  { id: 'f-lasagna', name: 'Lasagna', count: 1 },
  { id: 'f-meatballs', name: 'Meatballs', count: 3 },
] as const;

interface SampleRecipe {
  /**
  "Tonight", "Tuesday"
  */
  when: string;
  ingredients: readonly { id: string; name: string; amount?: string; store?: string }[];
  steps: readonly { text: string; uses?: readonly string[] }[];
}

const costco = 'Costco';
const traderJoes = "Trader Joe's";

/**
What each dinner needs and how to make it, by date.
*/
const writtenRecipes: Readonly<Record<string, SampleRecipe>> = {
  '2026-12-14': {
    when: 'Tonight',
    ingredients: [
      { id: 'i-chicken', name: 'Chicken thighs', amount: '1½ lb', store: costco },
      { id: 'g-peppers', name: 'Bell peppers', amount: '3', store: traderJoes },
      { id: 'i-onion', name: 'Onion', amount: '1' },
      { id: 'i-seasoning', name: 'Fajita seasoning', amount: '2 tbsp' },
      { id: 'g-tortillas', name: 'Tortillas', amount: '8', store: traderJoes },
      { id: 'i-rice', name: 'Rice', amount: '2 cups' },
      { id: 'i-avocados', name: 'Avocados', amount: '2', store: traderJoes },
      { id: 'i-limes', name: 'Limes', amount: '1' },
    ],
    steps: [
      { text: 'Start the rice.', uses: ['Rice'] },
      {
        text: 'Slice the chicken, peppers and onion into strips.',
        uses: ['Chicken thighs', 'Bell peppers', 'Onion'],
      },
      {
        text: 'Cook the chicken in a hot pan with the seasoning, about 6 minutes.',
        uses: ['Fajita seasoning'],
      },
      { text: 'Add the peppers and onion and cook until soft.' },
      {
        text: 'Mash the avocados with lime and salt. Warm the tortillas.',
        uses: ['Avocados', 'Limes', 'Tortillas'],
      },
    ],
  },
  '2026-12-15': {
    when: 'Tuesday',
    ingredients: [
      { id: 'g-pork', name: 'Pork shoulder', amount: '4 lb', store: costco },
      { id: 'i-bbq', name: 'Barbecue sauce', amount: '1 cup' },
      { id: 'i-onion2', name: 'Onion', amount: '1' },
      { id: 'i-sugar', name: 'Brown sugar', amount: '2 tbsp' },
      { id: 'g-slaw', name: 'Coleslaw mix', amount: '1 bag', store: traderJoes },
      { id: 'i-rolls', name: 'Rolls', amount: '8', store: costco },
    ],
    steps: [
      {
        text: 'Rub the pork with brown sugar, salt and pepper.',
        uses: ['Pork shoulder', 'Brown sugar'],
      },
      { text: 'Put it in the crock pot on the onion, on low, by 9 am.', uses: ['Onion'] },
      {
        text: 'At 5, pull it apart with two forks and stir in the sauce.',
        uses: ['Barbecue sauce'],
      },
      { text: 'Toss the coleslaw. Serve on rolls.', uses: ['Coleslaw mix', 'Rolls'] },
    ],
  },
  '2026-12-16': {
    when: 'Wednesday',
    ingredients: [
      { id: 'i-penne', name: 'Penne', amount: '1 lb' },
      { id: 'i-sauce', name: 'Tomato sauce', amount: '1 jar' },
      { id: 'i-mozz', name: 'Mozzarella', amount: '8 oz', store: costco },
      { id: 'i-sausage', name: 'Sausage', amount: '1 lb', store: costco },
      { id: 'g-salad', name: 'Salad kit', amount: '1', store: traderJoes },
    ],
    steps: [
      { text: 'Boil the pasta two minutes short of done.', uses: ['Penne'] },
      {
        text: 'Brown the sausage, then stir in the sauce and pasta.',
        uses: ['Sausage', 'Tomato sauce'],
      },
      { text: 'Top with cheese and bake at 400 for 20 minutes.', uses: ['Mozzarella'] },
    ],
  },
  '2026-12-17': {
    when: 'Thursday',
    ingredients: [{ id: 'i-leftover', name: 'Pulled pork from Tuesday' }],
    steps: [],
  },
  '2026-12-18': { when: 'Friday', ingredients: [], steps: [] },
  '2026-12-19': {
    when: 'Saturday',
    ingredients: [
      { id: 'i-beef', name: 'Ground beef', amount: '2 lb', store: costco },
      { id: 'g-buns', name: 'Buns', amount: '2 packs', store: costco },
      { id: 'i-cheese', name: 'Cheese slices', amount: '8' },
      { id: 'i-lettuce', name: 'Lettuce', amount: '1 head', store: traderJoes },
      { id: 'i-corn', name: 'Corn', amount: '6 ears', store: traderJoes },
      { id: 'i-chips', name: 'Chips', amount: '1 bag' },
    ],
    steps: [
      { text: 'Shape the beef into eight patties and salt them.', uses: ['Ground beef'] },
      {
        text: 'Grill four minutes a side. Cheese on for the last minute.',
        uses: ['Cheese slices'],
      },
      { text: 'Grill the corn alongside. Toast the buns.', uses: ['Corn', 'Buns'] },
    ],
  },
};

/**
What each dinner needs and how to make it, by the date it falls on in the
week that holds `today`.
*/
export function recipesFor(today: Day): Readonly<Record<string, SampleRecipe>> {
  return Object.fromEntries(
    Object.entries(writtenRecipes).map(([date, recipe]) => [inWeekOf(date, today), recipe]),
  );
}

/**
Every recipe, for what does not care which day it is on.
*/
export const sampleRecipes = Object.values(writtenRecipes);

/**
Things on the grocery list that are not for a dinner.
*/
export const sampleStaples = [
  { id: 'g-tp', name: 'Toilet paper', store: costco },
  { id: 'g-milk', name: 'Milk' },
  { id: 'g-eggs', name: 'Eggs' },
] as const;

/**
Ingredients that were put on the grocery list when the week was planned.
*/
export const sampleListed: ReadonlySet<string> = new Set([
  'g-peppers',
  'g-tortillas',
  'g-pork',
  'g-slaw',
  'g-salad',
  'g-buns',
]);

const stillToBuy = new Set(['g-peppers', 'g-pork', 'g-slaw', 'g-salad', 'g-buns']);

/**
What is in the house when the screen opens, by ingredient or grocery id:
every ingredient except the ones still to buy, plus the eggs.
*/
export const sampleHave: Readonly<Record<string, boolean>> = Object.fromEntries([
  ...Object.values(sampleRecipes)
    .flatMap((recipe) => recipe.ingredients)
    .filter((ingredient) => !stillToBuy.has(ingredient.id))
    .map((ingredient) => [ingredient.id, true] as const),
  ['g-eggs', true] as const,
]);

/**
Dinners to choose from when planning a day: the family's usual ones. What is in stock is listed separately.
*/
export const dinnerOptions = [
  { id: 'o-fajitas', title: 'Chicken fajitas', photo: fajitas, note: '30 minutes' },
  { id: 'o-pasta', title: 'Pasta bake', photo: pastaBake, note: '45 minutes' },
  { id: 'o-burgers', title: 'Burgers', photo: burgers, note: '40 minutes' },
  { id: 'o-pork', title: 'Crock pot pulled pork', photo: pulledPork, note: '8 hours, hands off' },
  { id: 'o-pizza', title: 'Pizza night', photo: pizza, note: 'Order in' },
  { id: 'o-leftovers', title: 'Leftovers', note: 'Nothing to cook' },
] as const;
