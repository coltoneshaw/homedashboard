import type { Placement } from '@/shared/board';

/**
How the House screen starts: lights and speakers over scenes, cameras and
the things to check down the right.
*/
const defaults: readonly Placement[] = [
  { id: 'house.lights', widget: 'house.lights', size: '2x2' },
  { id: 'house.speakers', widget: 'house.speakers', size: '2x2' },
  { id: 'house.around', widget: 'house.around', size: '2x3' },
  { id: 'house.scenes', widget: 'house.scenes', size: '2x1' },
  { id: 'house.cameras', widget: 'house.cameras', size: '1x1' },
  { id: 'house.vacuum', widget: 'house.vacuum', size: '1x1' },
];

/**
The House board: its key and the tiles it starts with.
*/
export const houseBoard = { key: 'house', defaults };
