import { useState } from 'react';
import { ArrangeButton, Board, Screen, useBoardLayout } from '@/shared/board';
import type { Placement } from '@/shared/board';
import { PageBar, samplePeople, SchemeToggle } from '@/shared/ds';

/**
How the Movies screen starts: Friday's film and the requests down the left,
the search box over the two shelves on the right.
*/
const defaults: readonly Placement[] = [
  { id: 'movies.friday', widget: 'movies.friday', size: '2x2' },
  { id: 'movies.search', widget: 'movies.search', size: '4x1' },
  { id: 'movies.home', widget: 'movies.home', size: '4x1' },
  { id: 'movies.waiting', widget: 'movies.waiting', size: '2x1' },
  { id: 'movies.new', widget: 'movies.new', size: '4x2' },
  { id: 'movies.coming', widget: 'movies.coming', size: '1x1' },
  { id: 'movies.notice', widget: 'movies.notice', size: '1x1' },
];

/**
The Movies screen, a board drafted on sample data: the film for Friday's
family movie night, what is ready to watch at home, and new releases the
kids can ask for. A request waits for a parent, who says yes or not this one.
*/
export function MoviesPage() {
  const [isArranging, setIsArranging] = useState(false);
  const layout = useBoardLayout('movies', { defaults });
  return (
    <Screen
      active="/movies"
      people={samplePeople}
      header={
        <PageBar
          title="Movies"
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
