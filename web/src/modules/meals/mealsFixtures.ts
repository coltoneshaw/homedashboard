import burgers from '@/shared/sample/pictures/burgers.svg';
import fajitas from '@/shared/sample/pictures/fajitas.svg';
import pastaBake from '@/shared/sample/pictures/pastaBake.svg';
import pizza from '@/shared/sample/pictures/pizza.svg';
import pulledPork from '@/shared/sample/pictures/pulledPork.svg';
import { samplePeople } from '@/shared/ds';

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
