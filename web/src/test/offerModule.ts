import { IconRun } from '@tabler/icons-react';
import {
  defineGoalOffer,
  defineGoalTemplate,
  defineModule,
  defineWidget,
  noSettings,
} from '@/shared/board';

/**
A module that exists only in tests: one widget, one thing it offers as a goal
and one template whose board mixes a Goals tile, named by id, with its own.
It is the screen half of the fake offer, passed to `renderModule` as
`beside`. It is not under `src/modules`, which the server's list must equal.
*/
export const offerModule = defineModule({
  id: 'offer',
  name: 'Offer',
  widgets: [
    defineWidget({
      id: 'offer.week',
      name: 'The week',
      sizes: ['2x1', '1x1'],
      parse: noSettings,
      Component: () => null,
    }),
  ],
  goalOffers: [defineGoalOffer({ type: 'offer.miles', icon: IconRun })],
  goalTemplates: [
    defineGoalTemplate({
      id: 'offer.marathon',
      name: 'Marathon',
      blurb: 'Weekly miles up to race day.',
      type: 'offer.miles',
      form: {
        title: 'Marathon',
        frame: 'repeating',
        period: 'week',
        targetMilli: 20_000,
        dueInDays: 120,
      },
      board: [
        { widget: 'goals.goal', size: '2x2' },
        { widget: 'offer.week', size: '2x1' },
      ],
    }),
  ],
});
