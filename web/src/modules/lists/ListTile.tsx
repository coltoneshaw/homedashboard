import { useMediaQuery } from '@mantine/hooks';
import type { WidgetProperties } from '@/shared/board';
import { Text, Tile } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { ListSettings } from './listSettings';
import { ListView } from './ListView';
import { useList } from './useLists';

/**
A list a parent made, on a board: one column of whole rows until the tile is
wide enough for two, then "+N more", which opens the whole list over the board.
*/
export function ListTile({ settings }: WidgetProperties<ListSettings>) {
  if (settings.listId === 0)
    return (
      <Tile label="List">
        <Text tone="quiet">No list picked</Text>
      </Tile>
    );
  return <PickedList id={settings.listId} />;
}

function PickedList({ id }: { id: number }) {
  const list = useList(id);
  // A phone scrolls the page as a whole: the list grows to show every row.
  const isPhone = useMediaQuery('(max-width: 62em)', false, { getInitialValueInEffect: false });
  return (
    <QueryState query={list} errorTitle="Could not load the list">
      {(detail) => <ListView list={detail} isGrowing={isPhone} canPopOut={!isPhone} />}
    </QueryState>
  );
}
