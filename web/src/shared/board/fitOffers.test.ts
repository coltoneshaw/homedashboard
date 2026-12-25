import { describe, expect, it } from 'vitest';
import { fitOffers } from './fitOffers';
import type { Placement, Widget } from './widget';

const widgets = new Map<string, Pick<Widget, 'sizes' | 'lastSizes'>>([
  ['house.lights', { sizes: ['2x2', '2x1'] }],
  ['house.scenes', { sizes: ['2x1', '1x1'], lastSizes: ['1x1'] }],
]);
const widget = (id: string) => widgets.get(id) as Widget | undefined;
const shown: Placement[] = [
  { id: 'house.lights', widget: 'house.lights', size: '2x2' },
  { id: 'house.scenes', widget: 'house.scenes', size: '2x1' },
  { id: 'gone', widget: 'gone.widget', size: '1x1' },
];

describe('fitOffers: only a board showing its defaults is fitted to the page', () => {
  it.each([
    [
      'its defaults',
      false,
      false,
      [{ sizes: ['2x2', '2x1'] }, { sizes: ['2x1', '1x1'], lastSizes: ['1x1'] }],
    ],
    // A parent set its sizes and order: drawn as set, never stepped down or moved.
    ['arranged by a parent', true, false, undefined],
    ['before its tiles are known', false, true, undefined],
  ])('%s', (_name, isArranged, isHeld, offers) => {
    expect(fitOffers({ shown, widget, isArranged, isHeld })).toEqual(offers);
  });
});
