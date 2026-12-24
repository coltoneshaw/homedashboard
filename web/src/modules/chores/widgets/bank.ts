import { defineWidget, noSettings } from '@/shared/board';
import { StarBankPreview, StarBankTile } from './StarBankTile';

export const starBankWidget = defineWidget({
  id: 'chores.bank',
  name: 'Family stars',
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  Component: StarBankTile,
  Preview: StarBankPreview,
  // What the server sends before anyone has earned or spent anything.
  emptyState: {
    'GET /stars': () => ({
      balance: 0,
      spinCost: 20,
      starsToSpin: 20,
      addedThisWeek: 0,
      spentThisWeek: 0,
      lights: [],
    }),
    'GET /rewards': () => ({ balance: 0, spinCost: 20, starsToSpin: 20, rewards: [] }),
    'GET /chores': () => ({
      date: '2026-12-14',
      weekStart: '2026-12-14',
      weekEnd: '2026-12-20',
      monthStart: '2026-12-01',
      family: { doneSoFar: 0, dueSoFar: 0, starsThisWeek: 0, starsLastWeek: 0 },
      people: [],
      grabs: [],
      days: [],
      isMoreForParents: false,
      defaultStars: 1,
    }),
  },
});
