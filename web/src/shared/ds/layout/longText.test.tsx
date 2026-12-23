import { IconSun } from '@tabler/icons-react';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { samplePeople } from '../fixtures/peopleFixtures';
import { ListRow } from '../lists/ListRow';
import { RowList } from '../lists/RowList';
import { Dock } from './Dock';
import { PageBar } from './PageBar';
import { Tile } from './Tile';
import { WallHeader } from './WallHeader';

const long = 'A very long name that goes on and on and would never fit in the space it is given '
  .repeat(3)
  .trim();

// jsdom has no layout, so these check the rules that make a long name cut with
// an ellipsis; e2e/phoneFit.spec.ts measures it in a real browser at 390 px.
function isCut(element: HTMLElement): boolean {
  return element.dataset['truncate'] !== undefined || element.dataset['lineClamp'] !== undefined;
}

describe('a very long name', () => {
  it('is cut with an ellipsis in a Tile label', () => {
    renderUi(
      <Tile label={long} hint={long}>
        body
      </Tile>,
    );
    expect(screen.getAllByText(long).every((element) => isCut(element))).toBe(true);
  });

  it('is cut in a ListRow and its detail', () => {
    renderUi(
      <RowList label="Pots">
        <ListRow name={long} detail={long} value="3" />
      </RowList>,
    );
    expect(screen.getAllByText(long).every((element) => isCut(element))).toBe(true);
  });

  it('is cut in a PageBar title', () => {
    renderUi(<PageBar title={long} />);
    expect(isCut(screen.getByRole('heading', { name: long }))).toBe(true);
  });

  // A date is never cut: on a short row it gives way to its short form instead.
  it('is whole in a WallHeader date, beside its short form', () => {
    renderUi(<WallHeader time="10:05" date={long} shortDate="Mon, Dec 14" pills={[]} />);
    const date = screen.getByRole('heading', { name: long });
    expect(isCut(date)).toBe(false);
    expect(date).toHaveTextContent('Mon, Dec 14');
  });

  it('keeps every dock screen as a link in the one row', () => {
    renderUi(
      <Dock
        active="/a"
        items={[1, 2, 3, 4, 5, 6, 7, 8].map((n) => ({
          to: `/m${String(n)}`,
          label: `Module ${String(n)}`,
          icon: IconSun,
        }))}
        people={samplePeople}
        isReading={false}
        onToggleReading={() => undefined}
        onTalk={() => undefined}
      />,
    );
    expect(screen.getAllByRole('link', { name: /^Module/ })).toHaveLength(8);
  });
});
