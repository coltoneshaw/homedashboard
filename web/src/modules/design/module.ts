import { defineModule, defineSheet, defineWidget, noSettings } from '@/shared/board';
import { DesignPage } from './DesignPage';
import { ArrangeMockupA, ArrangeMockupB } from './mockups/ArrangeMockup';
import { ArrangeMockupC, ArrangeMockupD } from './mockups/ArrangeMockup2';
import { ArrangeMockup3C, ArrangeMockup3D } from './mockups/ArrangeMockup3';
import { KidsMoneyMockup } from './mockups/KidsMoneyMockup';
import { PhoneMockup } from './mockups/PhoneMockup';
import { TileStatesMockup } from './mockups/TileStatesMockup';
import { PlaygroundPage } from './PlaygroundPage';
import { AboutTile, CountsTile, ListTile, NeedsTile, ThingSheet, WhoTile } from './playgroundThing';

// The playground's made-up widgets are for a made-up thing, so they are
// offered only on its board and never on a board the family uses.
const forThing = { subject: 'design.thing', parse: noSettings } as const;

/**
The design system page: every part with how to use it, and the playground
where every board part is tried together.
*/
export const designModule = defineModule({
  id: 'design',
  name: 'Design system',
  routes: [
    { path: '/design', Component: DesignPage },
    {
      path: '/design/widgets',
      Component: PlaygroundPage,
      title: 'Widget playground',
      parent: '/design',
    },
    {
      path: '/design/mockups/tile-states',
      Component: TileStatesMockup,
      title: 'Tile states mockup',
      parent: '/design',
    },
    {
      path: '/design/mockups/money-kids',
      Component: KidsMoneyMockup,
      title: "Kids' Money mockup",
      parent: '/design',
    },
    {
      path: '/design/mockups/arrange-a',
      Component: ArrangeMockupA,
      title: 'Arrange mockup, option A',
      parent: '/design',
    },
    {
      path: '/design/mockups/arrange-b',
      Component: ArrangeMockupB,
      title: 'Arrange mockup, option B',
      parent: '/design',
    },
    {
      path: '/design/mockups/arrange-c',
      Component: ArrangeMockupC,
      title: 'Arrange mockup, option C',
      parent: '/design',
    },
    {
      path: '/design/mockups/arrange-d',
      Component: ArrangeMockupD,
      title: 'Arrange mockup, option D',
      parent: '/design',
    },
    {
      path: '/design/mockups/arrange-3c',
      Component: ArrangeMockup3C,
      title: 'Arrange mockup, round 3, option C',
      parent: '/design',
    },
    {
      path: '/design/mockups/arrange-3d',
      Component: ArrangeMockup3D,
      title: 'Arrange mockup, round 3, option D',
      parent: '/design',
    },
    {
      path: '/design/mockups/phone',
      Component: PhoneMockup,
      title: 'Phone mockup',
      parent: '/design',
    },
  ],
  widgets: [
    defineWidget({
      ...forThing,
      id: 'design.about',
      name: 'The thing itself',
      sizes: ['2x1', '2x2', '3x1'],
      Component: AboutTile,
    }),
    defineWidget({
      ...forThing,
      id: 'design.list',
      name: 'A long list',
      sizes: ['2x3', '2x2', '3x3'],
      Component: ListTile,
    }),
    defineWidget({
      ...forThing,
      id: 'design.counts',
      name: 'Counts and figures',
      sizes: ['2x1', '2x2', '3x1'],
      Component: CountsTile,
    }),
    defineWidget({
      ...forThing,
      id: 'design.who',
      name: 'Somebody does it',
      sizes: ['1x1', '2x1'],
      Component: WhoTile,
    }),
    defineWidget({
      ...forThing,
      id: 'design.needs',
      name: 'Needs Money',
      sizes: ['1x1', '2x1'],
      needsModules: ['money'],
      Component: NeedsTile,
    }),
  ],
  sheets: [defineSheet({ id: 'design.thing', Component: ThingSheet })],
});
