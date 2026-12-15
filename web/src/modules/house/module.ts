import { IconHome } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { HousePage } from './HousePage';
import {
  aroundWidget,
  camerasWidget,
  lightsSheet,
  lightsWidget,
  sampleNoticeWidget,
  scenesWidget,
  speakersWidget,
} from './widgets';

/**
Lights, scenes, speakers and signals.
*/
export const houseModule = defineModule({
  id: 'house',
  name: 'House',
  nav: { to: '/house', label: 'House', icon: IconHome },
  routes: [{ path: '/house', Component: HousePage }],
  widgets: [
    lightsWidget,
    scenesWidget,
    speakersWidget,
    camerasWidget,
    aroundWidget,
    sampleNoticeWidget,
  ],
  sheets: [lightsSheet],
});
