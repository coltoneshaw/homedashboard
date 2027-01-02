import { Menu } from '@mantine/core';
import { useState } from 'react';
import { useNavigate } from 'react-router';
import type { Project } from '@/lib/wire';
import { Button, ConfirmDialog, Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { ProjectDayDialog } from './ProjectDayDialog';
import { GoalsDialog } from './ProjectGoals';
import { GuestsDialog } from './ProjectGuests';
import { MoneyDialog } from './ProjectMoney';
import { AddListDialog, ListsDialog } from './ProjectLists';
import {
  useChangeProject,
  useProjects,
  useProjectState,
  useSaveTemplate,
} from './useBoardTemplates';
import { useRemoveBoard, useRenameBoard } from './useMadeBoards';

interface Draft {
  name: string;
}

const fields: readonly FormField<Draft>[] = [
  {
    kind: 'text',
    key: 'name',
    label: 'Name',
    description: '40 characters at most',
    isRequired: true,
    maxLength: 40,
  },
];

/**
The Board button of a board a parent made: Rename, and Remove, which asks
first. A project's board also offers Save as a template and Put away. The
server says who may; a refusal is shown in the form.
*/
export function BoardMenu({ boardKey, name }: { boardKey: string; name: string }) {
  const navigate = useNavigate();
  const renameBoard = useRenameBoard();
  const changeProject = useChangeProject();
  const remove = useRemoveBoard();
  const [isOpen, setIsOpen] = useState(false);
  const [isRemoving, setIsRemoving] = useState(false);
  const [draft, setDraft] = useState<Draft>({ name });
  const project = useProjects().data?.find((each) => each.boardKey === boardKey);
  const close = () => {
    setIsOpen(false);
  };
  // A project is renamed as a project, so its list takes the name too.
  const rename = project ? changeProject : renameBoard;
  const startRename = () => {
    setDraft({ name });
    rename.reset();
    setIsOpen(true);
  };
  return (
    <>
      {project ? (
        <ProjectMenu project={project} onRename={startRename} />
      ) : (
        <Button kind="quiet" onClick={startRename}>
          Board
        </Button>
      )}
      <Dialog opened={isOpen} onClose={close} title={name}>
        <Form
          fields={fields}
          value={draft}
          onChange={setDraft}
          submitLabel="Rename"
          onCancel={close}
          isBusy={rename.isPending}
          error={rename.error?.message}
          footStart={
            <Button
              kind="danger"
              onClick={() => {
                setIsOpen(false);
                setIsRemoving(true);
              }}
            >
              Remove
            </Button>
          }
          onSubmit={(done) => {
            if (project) {
              changeProject.mutate(
                { id: project.id, change: { name: done.name.trim() } },
                { onSuccess: close },
              );
              return;
            }
            renameBoard.mutate({ key: boardKey, name: done.name.trim() }, { onSuccess: close });
          }}
        />
      </Dialog>
      <ConfirmDialog
        opened={isRemoving}
        title={`Remove ${name}?`}
        confirmLabel="Remove the board"
        cancelLabel="Keep it"
        onClose={() => {
          setIsRemoving(false);
        }}
        onConfirm={async () => {
          await remove.mutateAsync(boardKey);
          void navigate('/today', { replace: true });
        }}
      >
        The board and its tiles go. What the tiles showed is not touched. This cannot be undone.
      </ConfirmDialog>
    </>
  );
}

interface Saving {
  name: string;
}

const savingFields: readonly FormField<Saving>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true, maxLength: 60 },
];

interface PuttingAway {
  isSaved: boolean;
  name: string;
}

const awayFields: readonly FormField<PuttingAway>[] = [
  { kind: 'switch', key: 'isSaved', label: 'Save as a template too' },
  {
    kind: 'text',
    key: 'name',
    label: 'Template name',
    isRequired: true,
    maxLength: 60,
    isShown: (draft) => draft.isSaved,
  },
];

/**
A project's board: Add a list, Lists (when it has more than its tasks list),
Link a goal, Link a budget, Guests, Rename, Change day, Save as a template and Put away. Put away can save
it as a template on the way; Admin, Projects brings it back.
*/
function ProjectMenu({ project, onRename }: { project: Project; onRename: () => void }) {
  const navigate = useNavigate();
  const save = useSaveTemplate();
  const state = useProjectState();
  const [isSaving, setIsSaving] = useState(false);
  const [isAway, setIsAway] = useState(false);
  const [isDay, setIsDay] = useState(false);
  const [isAdding, setIsAdding] = useState(false);
  const [isLists, setIsLists] = useState(false);
  const [isGoals, setIsGoals] = useState(false);
  const [isMoney, setIsMoney] = useState(false);
  const [isGuests, setIsGuests] = useState(false);
  const hasMoreLists =
    project.lists.some((list) => !list.isTasks) || (project.putAwayLists ?? []).length > 0;
  const [saving, setSaving] = useState<Saving>({ name: project.name });
  const [away, setAway] = useState<PuttingAway>({ isSaved: false, name: project.name });
  // Put away is two writes. The button waits for both, and a template saved before the
  // second one failed is not saved again when it is pressed once more.
  const [isPutting, setIsPutting] = useState(false);
  const [savedAs, setSavedAs] = useState<string | undefined>();
  return (
    <>
      <Menu position="bottom-end" shadow="md">
        <Menu.Target>
          <Button kind="quiet">Board</Button>
        </Menu.Target>
        <Menu.Dropdown>
          <Menu.Item
            onClick={() => {
              setIsAdding(true);
            }}
          >
            Add a list
          </Menu.Item>
          {hasMoreLists && (
            <Menu.Item
              onClick={() => {
                setIsLists(true);
              }}
            >
              Lists
            </Menu.Item>
          )}
          <Menu.Item
            onClick={() => {
              setIsGoals(true);
            }}
          >
            Link a goal
          </Menu.Item>
          <Menu.Item
            onClick={() => {
              setIsMoney(true);
            }}
          >
            Link a budget
          </Menu.Item>
          <Menu.Item
            onClick={() => {
              setIsGuests(true);
            }}
          >
            Guests
          </Menu.Item>
          <Menu.Divider />
          <Menu.Item onClick={onRename}>Rename</Menu.Item>
          <Menu.Item
            onClick={() => {
              setIsDay(true);
            }}
          >
            Change day
          </Menu.Item>
          <Menu.Item
            onClick={() => {
              setSaving({ name: project.name });
              save.reset();
              setIsSaving(true);
            }}
          >
            Save as a template
          </Menu.Item>
          <Menu.Item
            onClick={() => {
              setAway({ isSaved: false, name: project.name });
              setSavedAs(undefined);
              save.reset();
              state.reset();
              setIsAway(true);
            }}
          >
            Put away
          </Menu.Item>
        </Menu.Dropdown>
      </Menu>
      <AddListDialog
        project={project}
        opened={isAdding}
        onClose={() => {
          setIsAdding(false);
        }}
      />
      <ListsDialog
        project={project}
        opened={isLists}
        onClose={() => {
          setIsLists(false);
        }}
      />
      <GoalsDialog
        project={project}
        opened={isGoals}
        onClose={() => {
          setIsGoals(false);
        }}
      />
      <MoneyDialog
        project={project}
        opened={isMoney}
        onClose={() => {
          setIsMoney(false);
        }}
      />
      <GuestsDialog
        project={project}
        opened={isGuests}
        onClose={() => {
          setIsGuests(false);
        }}
      />
      <ProjectDayDialog
        project={project}
        opened={isDay}
        onClose={() => {
          setIsDay(false);
        }}
      />
      <Dialog
        opened={isSaving}
        onClose={() => {
          setIsSaving(false);
        }}
        title="Save as a template"
      >
        <Form
          fields={savingFields}
          value={saving}
          onChange={setSaving}
          submitLabel="Save"
          onCancel={() => {
            setIsSaving(false);
          }}
          isBusy={save.isPending}
          error={save.error?.message}
          onSubmit={(done) => {
            save.mutate(
              { id: project.id, name: done.name.trim() },
              {
                onSuccess: () => {
                  setIsSaving(false);
                },
              },
            );
          }}
        />
      </Dialog>
      <Dialog
        opened={isAway}
        onClose={() => {
          setIsAway(false);
        }}
        title={`Put away ${project.name}?`}
      >
        <Form
          fields={awayFields}
          value={away}
          onChange={setAway}
          submitLabel="Put away"
          onCancel={() => {
            setIsAway(false);
          }}
          isBusy={isPutting}
          error={save.error?.message ?? state.error?.message}
          onSubmit={async (done) => {
            const name = done.name.trim();
            setIsPutting(true);
            try {
              if (savedAs !== name && done.isSaved) {
                await save.mutateAsync({ id: project.id, name });
                setSavedAs(name);
              }
              await state.mutateAsync({ id: project.id, isGoing: false });
              setIsAway(false);
              void navigate('/today', { replace: true });
            } finally {
              setIsPutting(false);
            }
          }}
        />
      </Dialog>
    </>
  );
}
