import { IconHome } from '@tabler/icons-react';
import { defineModule } from '@/shared/board';
import { HouseAdmin } from './HouseAdmin';
import { HouseLinkAdmin } from './HouseLinkAdmin';
import { VacuumRoomsAdmin } from './VacuumRoomsAdmin';
import { HousePage } from './HousePage';
import {
  aroundWidget,
  camerasWidget,
  lightsSheet,
  partsSheet,
  lightsWidget,
  scenesWidget,
  speakersWidget,
  vacuumWidget,
} from './widgets';

/**
Lights, scenes, speakers and signals.
*/
export const houseModule = defineModule({
  id: 'house',
  name: 'House',
  nav: { to: '/house', label: 'House', icon: IconHome },
  routes: [{ path: '/house', Component: HousePage }],
  widgets: [lightsWidget, scenesWidget, speakersWidget, camerasWidget, aroundWidget, vacuumWidget],
  sheets: [lightsSheet, partsSheet],
  admin: [
    {
      path: 'home-assistant',
      group: 'system',
      label: 'Home Assistant',
      about: 'The link from Home Assistant.',
      Component: HouseLinkAdmin,
    },
    {
      path: 'things',
      group: 'wall',
      label: 'Needs a PIN',
      about: 'Which things in the house ask for a parent’s PIN.',
      Component: HouseAdmin,
    },
    {
      path: 'vacuum-rooms',
      group: 'wall',
      label: 'Vacuum rooms',
      about: 'Which rooms a vacuum offers on its Rooms button.',
      Component: VacuumRoomsAdmin,
    },
  ],
});
