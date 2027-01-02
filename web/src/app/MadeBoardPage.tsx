import { Box } from '@mantine/core';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { Navigate, useLocation, useNavigate, useParams } from 'react-router';
import type { MadeBoard } from '@/lib/wire';
import { ThemedMantine } from '@/shared/ds';
import {
  BoardMenu,
  BoardPage,
  ProjectComing,
  useMadeBoards,
  useProjects,
  useShouldShowParentButtons,
} from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { NotFound } from './NotFound';

/**
A board a parent made, at /boards/{key}. The page is the board the server
sent this reader: a board it did not send is Page not found, the same as an
address nothing answers. One this page was showing that then drops out of
the list (removed on another screen, or a parent signed out) goes to Today.
A parent has the Board button (rename, remove), and a board just made opens
already arranging.
*/
export function MadeBoardPage() {
  const boards = useMadeBoards();
  if (boards.data) return <Shown list={boards.data} />;
  return (
    <Plain>
      <QueryState query={boards} errorTitle="Could not load the boards">
        {() => null}
      </QueryState>
    </Plain>
  );
}

/**
What a page that is not yet a board is drawn in: no screen is around it, so it brings the plain theme.
*/
function Plain({ children }: { children: ReactNode }) {
  return (
    <ThemedMantine surface="admin">
      <Box component="main">{children}</Box>
    </ThemedMantine>
  );
}

function Shown({ list }: { list: readonly MadeBoard[] }) {
  const { key = '' } = useParams();
  const { state } = useLocation() as { state: { isNew?: boolean } | null };
  const isParent = useShouldShowParentButtons();
  const navigate = useNavigate();
  // A board just made opens arranging once: the mark is taken off the address, so a reload does not arrange it again.
  const [startsArranging] = useState(state?.isNew === true);
  useEffect(() => {
    if (startsArranging) void navigate(`/boards/${key}`, { replace: true, state: null });
  }, [startsArranging, key, navigate]);
  const project = useProjects().data?.find((each) => each.boardKey === key);
  const board = list.find((each) => each.key === key);
  const [hadBoard, setHadBoard] = useState(board !== undefined);
  if (board && !hadBoard) setHadBoard(true);
  if (!board) return hadBoard ? <Navigate to="/today" replace /> : <NotFound />;
  return (
    <BoardPage
      board={board.key}
      defaults={[]}
      title={board.name}
      active={`/boards/${board.key}`}
      startsArranging={startsArranging}
      tools={isParent ? <BoardMenu boardKey={board.key} name={board.name} /> : null}
    >
      {project && <ProjectComing project={project} />}
    </BoardPage>
  );
}
