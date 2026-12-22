import { defineModule } from '@/shared/board';
import { DesignPage } from './DesignPage';
import { HouseMockup } from './house/HouseMockup';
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
      path: '/design/mockups/house',
      Component: HouseMockup,
      title: 'House mockup',
      parent: '/design',
    },
  ],
});
