import { defineModule } from '@/shared/board';
import { DesignPage } from './DesignPage';
import { PhoneMockup } from './mockups/PhoneMockup';
import { TileStatesMockup } from './mockups/TileStatesMockup';
import { PlaygroundPage } from './PlaygroundPage';

/**
The design system page: every part with how to use it.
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
      path: '/design/mockups/phone',
      Component: PhoneMockup,
      title: 'Phone mockup',
      parent: '/design',
    },
  ],
});
