import { useLocation, useParams } from 'react-router';
import { BoardMenu, BoardPage, useMadeBoards, useShouldShowParentButtons } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { NotFound } from './NotFound';

/**
A board a parent made, at /boards/{key}. The page is the board the server
sent this reader: a board it did not send is Page not found, the same as an
address nothing answers. A parent has the Board button (rename, remove), and
a board just made opens already arranging.
*/
export function MadeBoardPage() {
  const { key = '' } = useParams();
  const { state } = useLocation() as { state: { isNew?: boolean } | null };
  const boards = useMadeBoards();
  const isParent = useShouldShowParentButtons();
  return (
    <QueryState query={boards} errorTitle="Could not load the boards">
      {(list) => {
        const board = list.find((each) => each.key === key);
        if (!board) return <NotFound />;
        return (
          <BoardPage
            board={board.key}
            defaults={[]}
            title={board.name}
            active={`/boards/${board.key}`}
            startsArranging={state?.isNew === true}
            tools={isParent ? <BoardMenu boardKey={board.key} name={board.name} /> : null}
          />
        );
      }}
    </QueryState>
  );
}
