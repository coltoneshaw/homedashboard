import { useParams } from 'react-router';
import { Page } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { ListView } from './ListView';
import { useList } from './useLists';

/**
A list's own page: every row, grown to its length, with the same rows, trash and
adding as its tile.
*/
export function ListPage() {
  const id = Number(useParams().id);
  const list = useList(id);
  return (
    <QueryState query={list} errorTitle="Could not load the list">
      {(detail) => (
        <Page title={detail.name}>
          <ListView list={detail} isGrowing canPopOut={false} />
        </Page>
      )}
    </QueryState>
  );
}
