import { defineWidget, noSettings } from '@/shared/board';
import { TravelPreview, TravelTile } from './TravelTile';

export const travelWidget = defineWidget({
  id: 'chores.travel',
  isParentsOnly: true,
  name: 'Travel',
  sizes: ['1x1', '2x1'],
  parse: noSettings,
  // What the server sends when nobody is going anywhere.
  emptyState: { 'GET /chores/trips': () => ({ trips: [] }) },
  Preview: TravelPreview,
  Component: TravelTile,
});
