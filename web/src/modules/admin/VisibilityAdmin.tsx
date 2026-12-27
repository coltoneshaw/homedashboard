import { Avatar, Box, Checkbox, Group, Stack } from '@mantine/core';
import {
  IconChevronDown,
  IconChevronRight,
  IconLock,
  IconPencil,
  IconUsers,
} from '@tabler/icons-react';
import { useState } from 'react';
import type { ReactNode } from 'react';
import type { Uses, VisibleThing } from '@/lib/wire';
import { useFamily, useRegistry } from '@/shared/board';
import type { FamilyPerson } from '@/shared/board';
import {
  Button,
  Dialog,
  Form,
  Icon,
  IconButton,
  Panel,
  PersonAvatar,
  pick,
  Text,
  Title,
  Notice,
} from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useSetVisibility, useVisibility } from './useVisibility';
import type { Audience } from './useVisibility';
import { UsesConfirm } from './UsesConfirm';
import { isUsed } from './uses';
import { useAskUses } from './useUses';
import classes from './VisibilityAdmin.module.css';

// What a parent answers in the dialog: everyone, or the children ticked. The parents are never asked about.
interface Answer {
  isEveryone: boolean;
  personIds: readonly number[];
}

function answerOf({ audience, personIds }: Audience): Answer {
  return { isEveryone: audience === 'everyone', personIds };
}

function audienceOf({ isEveryone, personIds }: Answer): Audience {
  if (isEveryone) return { audience: 'everyone', personIds: [] };
  return { audience: personIds.length > 0 ? 'people' : 'parents', personIds: [...personIds] };
}

/**
The thing whose lock holds this one, as the server says: its own rule is
locked, or the thing it names in `inheritedFrom` has a locked rule. The server
names the lock there even when the line has a rule of its own under it.
*/
function lockOf(thing: VisibleThing, from: VisibleThing | undefined): VisibleThing | undefined {
  if (thing.rule?.isLocked === true) return thing;
  return from?.rule?.isLocked === true ? from : undefined;
}

/**
The few words beside a line about where its answer comes from.
*/
function noteOf(
  thing: VisibleThing,
  from: VisibleThing | undefined,
  lock: VisibleThing | undefined,
): string | undefined {
  if (lock) return lock === thing ? 'Locked to parents' : `Locked by ${lock.name}`;
  return thing.inheritedFrom ? `From ${from?.name ?? thing.inheritedFrom}` : undefined;
}

interface MarkProperties {
  seen: Audience;
  kids: readonly FamilyPerson[];
}

/**
Who else sees a line, beside the parents: the whole family as one mark of
its own, a child as their face, and a lock where a line is kept from people
who see what it is in.
*/
function Mark({ seen, kids }: MarkProperties) {
  if (seen.audience === 'everyone')
    return (
      <Avatar
        size="sm"
        className={pick(classes, 'everyone')}
        title="Everyone"
        aria-label="Everyone"
      >
        <Icon of={IconUsers} size="xs" />
      </Avatar>
    );
  if (seen.audience === 'parents')
    return (
      <Avatar
        size="sm"
        className={pick(classes, 'kept')}
        title="Only parents"
        aria-label="Only parents"
      >
        <Icon of={IconLock} size="xs" />
      </Avatar>
    );
  return (
    <Group gap="xs" wrap="nowrap">
      {kids
        .filter((kid) => seen.personIds.includes(kid.id))
        .map((kid) => (
          <PersonAvatar key={kid.id} name={kid.name} color={kid.color} size="sm" />
        ))}
    </Group>
  );
}

/**
Who sees what. Every module lists what it keeps that can be shown to some of
the family and not the rest, as it arranges it: the calendars, the budget's
groups and the categories in each. The parents see everything. A line is
marked with who else sees it, and "From" the line above where that line decides. The server
answers every screen by these rules: what a child may not see is never sent
to them.
*/
export function VisibilityAdmin() {
  const { modules } = useRegistry();
  const { people } = useFamily();
  const visibility = useVisibility();
  const set = useSetVisibility();
  const [open, setOpen] = useState<readonly string[]>([]);
  const [picked, setPicked] = useState<readonly string[]>();
  const [editing, setEditing] = useState<{ ids: readonly string[]; answer: Answer }>();
  const ask = useAskUses();
  const [hiding, setHiding] = useState<{ audience: Audience; uses: Uses }>();
  const [isReading, setReading] = useState(false);
  const [readError, setReadError] = useState<Error>();
  const kids = people.filter((person) => person.isKid);
  const parents = people.filter((person) => !person.isKid);
  const { things } = visibility;
  const isPicking = picked !== undefined;

  const fields: readonly FormField<Answer>[] = [
    {
      kind: 'switch',
      key: 'isEveryone',
      label: 'Everyone',
      description: 'The whole family, and the wall when nobody is signed in.',
    },
    {
      kind: 'people',
      key: 'personIds',
      label: 'Or only these children',
      description: 'Nobody picked is the parents alone.',
      people: kids,
      isShown: (answer) => !answer.isEveryone,
    },
  ];

  const edited = things.filter((thing) => editing?.ids.includes(thing.id));
  // A refused change can leave the line locked after the refetch: then nothing here may change it.
  const isLocked = edited.some(
    (thing) =>
      lockOf(
        thing,
        things.find((each) => each.id === thing.inheritedFrom),
      ) !== undefined,
  );
  const close = () => {
    set.reset();
    setReadError(undefined);
    setHiding(undefined);
    setEditing(undefined);
  };
  const edit = (ids: readonly string[], answer: Answer) => {
    set.reset();
    setReadError(undefined);
    setEditing({ ids, answer });
  };
  const give = (ids: readonly string[], audience: Audience) => {
    setHiding(undefined);
    void set.give(ids, audience).then((isDone) => {
      if (!isDone) return;
      close();
      setPicked(undefined);
    });
  };
  // Showing it to fewer than everyone asks first when goals or tiles use it.
  const save = async (ids: readonly string[], audience: Audience) => {
    if (audience.audience === 'everyone') {
      give(ids, audience);
      return;
    }
    setReadError(undefined);
    setReading(true);
    try {
      const uses = await ask.ofThings(ids);
      if (isUsed(uses)) setHiding({ audience, uses });
      else give(ids, audience);
    } catch (error: unknown) {
      setReadError(error instanceof Error ? error : new Error('That did not work.'));
    } finally {
      setReading(false);
    }
  };

  const branch = (thing: VisibleThing, depth: number) => {
    const under = things.filter((each) => each.parent === thing.id);
    const isOpen = open.includes(thing.id);
    const seen = thing.effective;
    const from = things.find((each) => each.id === thing.inheritedFrom);
    // Kept for the parents for good, by its own rule or by what it is in: the server refuses anything else, so no control is drawn.
    const lock = lockOf(thing, from);
    const note = noteOf(thing, from, lock);
    let control: ReactNode = null;
    if (!lock && isPicking) {
      control = (
        <Checkbox
          aria-label={`Pick ${thing.name}`}
          checked={picked.includes(thing.id)}
          onChange={(event) => {
            setPicked(
              event.currentTarget.checked
                ? [...picked, thing.id]
                : picked.filter((id) => id !== thing.id),
            );
          }}
        />
      );
    } else if (!lock) {
      control = (
        <IconButton
          kind="soft"
          icon={IconPencil}
          isTouchSized
          label={`Change who sees ${thing.name}`}
          onClick={() => {
            edit([thing.id], answerOf(seen));
          }}
        />
      );
    }
    return (
      <Stack key={thing.id} gap={0} role="treeitem" aria-label={thing.name} aria-expanded={isOpen}>
        <Group justify="space-between" gap="sm" wrap="nowrap" pl={depth === 0 ? 0 : 'lg'}>
          <Group gap="xs" wrap="nowrap">
            {under.length > 0 ? (
              <IconButton
                kind="soft"
                icon={isOpen ? IconChevronDown : IconChevronRight}
                isTouchSized
                label={isOpen ? `Close ${thing.name}` : `Open ${thing.name}`}
                onClick={() => {
                  setOpen(isOpen ? open.filter((id) => id !== thing.id) : [...open, thing.id]);
                }}
              />
            ) : (
              <Box w="var(--wall-touch)" />
            )}
            <Text size="sm">{thing.name}</Text>
            {under.length > 0 ? (
              <Text size="sm" tone="quiet">
                {under.length}
              </Text>
            ) : null}
          </Group>
          <Group gap="sm" wrap="nowrap">
            {note ? (
              <Text size="sm" tone="quiet">
                {note}
              </Text>
            ) : null}
            <Mark seen={seen} kids={kids} />
            {control}
          </Group>
        </Group>
        {isOpen ? (
          <Stack gap={0} role="group" pl="lg">
            {under.map((each) => branch(each, depth + 1))}
          </Stack>
        ) : null}
      </Stack>
    );
  };

  return (
    <Stack gap="lg">
      <Group justify="space-between" gap="sm" align="flex-end">
        <Stack gap="xs">
          <Title order={2}>Visibility</Title>
          <Group gap="xs">
            {parents.map((parent) => (
              <PersonAvatar key={parent.id} name={parent.name} color={parent.color} size="sm" />
            ))}
            <Text size="sm" tone="quiet">
              Parents see everything. A mark on a line is who else sees it.
            </Text>
          </Group>
        </Stack>
        {isPicking ? (
          <Group gap="xs">
            <Button
              kind="primary"
              disabled={picked.length === 0}
              onClick={() => {
                edit(picked, { isEveryone: false, personIds: [] });
              }}
            >
              {`Edit the ${picked.length} picked`}
            </Button>
            <Button
              kind="quiet"
              onClick={() => {
                setPicked(undefined);
              }}
            >
              Cancel
            </Button>
          </Group>
        ) : (
          <Button
            kind="quiet"
            onClick={() => {
              setPicked([]);
            }}
          >
            Pick several
          </Button>
        )}
      </Group>
      <QueryState query={visibility.query} errorTitle="Could not load who sees what">
        {() => (
          <>
            {things.length === 0 ? (
              <Notice kind="empty" title="Nothing the dashboard keeps can be shown or hidden yet" />
            ) : null}
            {modules
              .filter((module) => things.some((thing) => thing.module === module.id))
              .map((module) => (
                <Stack key={module.id} gap="sm" component="section" aria-label={module.name}>
                  <Text kind="label" tone="quiet">
                    {module.name}
                  </Text>
                  <Panel kind="outlined" p="sm">
                    <Stack gap={0} role="tree" aria-label={`What ${module.name} keeps`}>
                      {things
                        .filter((thing) => thing.module === module.id && thing.parent === undefined)
                        .map((thing) => branch(thing, 0))}
                    </Stack>
                  </Panel>
                </Stack>
              ))}
          </>
        )}
      </QueryState>
      <Dialog
        opened={editing !== undefined && !isLocked && hiding === undefined}
        onClose={close}
        title={
          edited.length === 1
            ? `Who else sees ${edited[0]?.name ?? ''}`
            : `Who else sees the ${edited.length} picked`
        }
        centered
      >
        {editing ? (
          <Form
            fields={fields}
            value={editing.answer}
            onChange={(answer) => {
              setEditing({ ...editing, answer });
            }}
            onSubmit={(answer) => {
              void save(editing.ids, audienceOf(answer));
            }}
            isBusy={set.isBusy || isReading}
            error={(set.error ?? readError)?.message}
            onCancel={close}
          />
        ) : null}
        {edited.some((thing) => thing.rule) ? (
          <Button
            kind="quiet"
            disabled={set.isBusy}
            onClick={() => {
              void set
                .clear(edited.filter((thing) => thing.rule).map((thing) => thing.id))
                .then((isDone) => {
                  if (!isDone) return;
                  close();
                  setPicked(undefined);
                });
            }}
          >
            Use the page&apos;s setting
          </Button>
        ) : null}
      </Dialog>
      {editing && hiding ? (
        <UsesConfirm
          opened
          title={
            edited.length === 1
              ? `Hide ${edited[0]?.name ?? ''}?`
              : `Hide the ${String(edited.length)} picked?`
          }
          uses={hiding.uses}
          effect="hide"
          confirmLabel="Save"
          onConfirm={() => {
            give(editing.ids, hiding.audience);
          }}
          onClose={() => {
            setHiding(undefined);
          }}
        />
      ) : null}
    </Stack>
  );
}
