import { useState } from 'react';
import { useNavigate } from 'react-router';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import type { ProjectTemplate } from '@/lib/wire';
import { projectTiles } from './projectTiles';
import { useRegistry } from './registry';
import { templateTiles } from './templateTiles';
import { useBoardTemplates, useStartProject, useTemplateDetail } from './useBoardTemplates';
import { useSaveBoardAs } from './useSavedBoard';
import { useFamily } from './useFamily';
import { useMakeBoard } from './useMadeBoards';

interface Draft {
  from: string;
  name: string;
  day: string;
  start: string;
  end: string;
  helps: readonly number[];
  who: string;
}

const PARENTS = 'Parents only';
const EVERYONE = 'Everyone in the family';
const EMPTY = 'empty';
const BLANK: Draft = {
  from: EMPTY,
  name: '',
  day: '',
  start: '',
  end: '',
  helps: [],
  who: PARENTS,
};

interface Person {
  id: number;
  name: string;
  color: string;
}

const fieldsFor = (
  templates: readonly ProjectTemplate[],
  people: readonly Person[],
  draft: Draft,
): readonly FormField<Draft>[] => {
  const picked = (draft: Draft) => templates.find((t) => String(t.id) === draft.from);
  // The day's label is the template's own, so each label is a field shown for its templates.
  const dayLabels = [...new Set(templates.map((t) => t.dayLabel))];
  return [
    ...(templates.length > 0
      ? [
          {
            kind: 'select' as const,
            key: 'from' as const,
            label: 'Start from',
            options: [
              { value: EMPTY, label: 'Empty board' },
              // A parent's own come after the ones that come with the app, under Yours.
              ...templates.map((t) => ({
                value: String(t.id),
                label: t.name,
                ...(t.isSaved && { group: 'Yours' }),
              })),
            ],
          },
        ]
      : []),
    {
      kind: 'text',
      key: 'name',
      label: 'Name',
      description: '40 characters at most',
      isRequired: true,
      maxLength: 40,
    },
    ...dayLabels.map((label) => ({
      kind: 'date' as const,
      key: 'day' as const,
      label: label === 'On' ? 'The day' : label,
      placeholder: 'No day',
      isShown: (d: Draft) => picked(d)?.dayLabel === label,
    })),
    // Its hours on the day, both or neither: empty, it takes the whole day.
    // A day a project is done by has no hours.
    {
      kind: 'time',
      key: 'start',
      label: 'Starts',
      isPaired: true,
      isRequired: draft.end !== '',
      isShown: (d) => d.day !== '' && picked(d)?.dayLabel === 'On',
    },
    {
      kind: 'time',
      key: 'end',
      label: 'Ends',
      isRequired: draft.start !== '',
      isShown: (d) => d.day !== '' && picked(d)?.dayLabel === 'On',
    },
    {
      kind: 'people',
      key: 'helps',
      label: 'Who helps',
      people,
      isShown: (d) => picked(d) !== undefined,
    },
    {
      kind: 'select',
      key: 'who',
      label: 'Who sees it',
      options: [PARENTS, EVERYONE],
    },
  ];
};

/**
A new pick of template fills the name, unless a name was typed, and shows the
board to everyone, since the family has tasks on it. The first template picked
has everyone helping; a tap takes someone off.
*/
const pick = (
  templates: readonly ProjectTemplate[],
  people: readonly Person[],
  was: Draft,
  next: Draft,
): Draft => {
  if (next.from === was.from) return next;
  const before = templates.find((t) => String(t.id) === was.from);
  const after = templates.find((t) => String(t.id) === next.from);
  const isTyped = next.name.trim() !== '' && next.name !== before?.name;
  return {
    ...next,
    name: isTyped ? next.name : (after?.name ?? ''),
    who: after ? EVERYONE : PARENTS,
    helps: after ? (before ? next.helps : people.map((p) => p.id)) : [],
  };
};

/**
The small form a parent makes a board with: what it starts from, its name, and
whether the whole family sees it. A board from a template also has its day
and who helps. The new board opens straight away, ready to arrange.
*/
export function NewBoardDialog({ opened, onClose }: { opened: boolean; onClose: () => void }) {
  const navigate = useNavigate();
  const make = useMakeBoard();
  const start = useStartProject();
  const place = useSaveBoardAs();
  const templates = useBoardTemplates().data ?? [];
  const family = useFamily();
  const [draft, setDraft] = useState<Draft>(BLANK);
  const [wasOpen, setWasOpen] = useState(opened);
  const registry = useRegistry();
  const chosen = templates.find((t) => String(t.id) === draft.from);
  const detail = useTemplateDetail(chosen);
  const kept = detail.data?.tiles ?? [];
  // A refusal belongs to the try it answered: opening or closing the form clears it.
  if (wasOpen !== opened) {
    setWasOpen(opened);
    make.reset();
    start.reset();
  }
  const open = (key: string) => {
    setDraft(BLANK);
    onClose();
    void navigate(`/boards/${key}`, { state: { isNew: true } });
  };
  return (
    <Dialog opened={opened} onClose={onClose} title="New board">
      <Form
        fields={fieldsFor(templates, family.people, draft)}
        value={draft}
        onChange={(next) => {
          setDraft((was) => pick(templates, family.people, was, next));
        }}
        submitLabel="Make the board"
        onCancel={onClose}
        isBusy={make.isPending || start.isPending || place.isPending || detail.isFetching}
        error={make.error?.message ?? start.error?.message}
        onSubmit={(done) => {
          const name = done.name.trim();
          const isEveryone = done.who === EVERYONE;
          if (done.from === EMPTY) {
            make.mutate(
              { name, everyone: isEveryone },
              {
                onSuccess: (board) => {
                  open(board.key);
                },
              },
            );
            return;
          }
          start.mutate(
            {
              templateId: Number(done.from),
              name,
              ...(done.day !== '' && { day: done.day }),
              ...(templates.find((t) => String(t.id) === done.from)?.dayLabel === 'On' &&
                done.day !== '' &&
                done.start !== '' &&
                done.end !== '' && { startTime: done.start, endTime: done.end }),
              personIds: [...done.helps],
              isForEveryone: isEveryone,
            },
            {
              onSuccess: (project) => {
                const notes = templates.find((t) => String(t.id) === done.from)?.notes ?? [];
                // The board is made empty: its starting tiles go on after, a
                // saved template's own when it keeps some. If that fails it
                // opens empty, ready to arrange.
                const items =
                  kept.length > 0
                    ? templateTiles(kept, project, registry.widget)
                    : projectTiles(project, notes);
                place.mutate(
                  { key: project.boardKey, input: { items } },
                  {
                    onSettled: () => {
                      open(project.boardKey);
                    },
                  },
                );
              },
            },
          );
        }}
      />
    </Dialog>
  );
}
