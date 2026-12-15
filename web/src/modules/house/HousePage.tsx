import { useState } from 'react';
import { ArrangeButton, Board, Screen, useBoardLayout } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { PageBar, samplePeople, SchemeToggle } from '@/shared/ds';

/**
How the House screen starts: lights and speakers over scenes, cameras and
the sample notice, with the things to check down the right.
*/
const defaults: readonly Placement[] = [
  { id: 'house.lights', widget: 'house.lights', size: '2x2' },
  { id: 'house.speakers', widget: 'house.speakers', size: '2x2' },
  { id: 'house.around', widget: 'house.around', size: '2x3' },
  { id: 'house.scenes', widget: 'house.scenes', size: '2x1' },
  { id: 'house.cameras', widget: 'house.cameras', size: '1x1' },
  { id: 'house.notice', widget: 'house.notice', size: '1x1' },
];

/**
The House screen, a board drafted on sample data: a switch per room, scenes
that set the whole house in one tap, what each speaker is playing, the
cameras, and the things a family checks on the way out or up to bed.
*/
export function HousePage() {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('house', { defaults });
  return (
    <Screen
      active="/house"
      people={samplePeople}
      header={
        <PageBar
          title="House"
          actions={
            <>
              <ArrangeButton isArranging={isArranging} onChange={setIsArranging} layout={layout} />
              <SchemeToggle />
            </>
          }
        />
      }
    >
      <Board
        layout={layout}
        isArranging={isArranging}
        rows="fit"
        columns={{ base: 1, sm: 2, lg: 6 }}
      />
    </Screen>
  );
}
