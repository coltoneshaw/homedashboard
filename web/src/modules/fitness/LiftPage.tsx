import { Container, Group, Menu, Stack } from '@mantine/core';
import {
  IconArrowDown,
  IconArrowUp,
  IconDots,
  IconMinus,
  IconPlus,
  IconTrash,
} from '@tabler/icons-react';
import { useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router';
import type { FitnessSession, FitnessSessionLift } from '@/lib/wire';
import { Page, useFamily } from '@/shared/board';
import {
  Badge,
  Button,
  ConfirmDialog,
  FailCallout,
  Icon,
  IconButton,
  ListRow,
  pick,
  Panel,
  PersonAvatar,
  PressRow,
  Text,
  ViewSwitcher,
} from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useWeightUnit } from './fitnessSettings';
import { clockOfSeconds, tenthsText } from './fitnessWords';
import { LiftStart } from './LiftStart';
import { LiftWeight } from './LiftWeight';
import { RunCard } from './RunCard';
import classes from './LiftPage.module.css';
import { nextSet, nextText, roundText, setLabel, setsOf, tapped, type Round } from './sessionWords';
import {
  useAddSessionSet,
  useRemoveSessionSet,
  useChangeSessionSet,
  useDropSession,
  useFinishSession,
  useFitnessSessions,
  useMoveSessionLift,
  useRemoveSessionLift,
} from './useFitnessSessions';
import { SessionAddLift } from './SessionAddLift';
import { useStrength } from './useStrength';

const rounds: { value: Round; label: string }[] = [
  { value: 'workout', label: 'Workout' },
  { value: 'warmup', label: 'Warmup' },
];

/**
A lift in progress, set by set: tap a set when it is done, tap again for a rep
fewer, then Finish saves it as a workout. Parents only.
*/
export function LiftPage() {
  const sessions = useFitnessSessions();
  const [search, setSearch] = useSearchParams();
  const { people } = useFamily();
  const [round, setRound] = useState<Round>('workout');
  const [isDropping, setIsDropping] = useState(false);
  const navigate = useNavigate();
  const drop = useDropSession();
  const list = sessions.data?.sessions ?? [];
  const wanted = search.get('person');
  const session = list.find((each) => String(each.personId) === wanted) ?? list[0];
  const person = people.find((each) => each.id === session?.personId);
  const others = list.length > 1 ? list : [];
  return (
    <Page
      title={session?.kind === 'run' ? 'Run' : 'Lift'}
      parent="/fitness"
      {...(person && {
        lead: <PersonAvatar name={person.name} color={person.color} size="lg" />,
      })}
      {...(others.length > 0 &&
        session && {
          controls: (
            <ViewSwitcher
              label="Whose lift"
              options={others.map((each) => ({
                value: String(each.personId),
                label: people.find((p) => p.id === each.personId)?.name ?? each.title,
              }))}
              value={String(session.personId)}
              onChange={(id) => {
                setSearch({ person: id });
              }}
            />
          ),
        })}
      {...(session && {
        actions: (
          <Button
            kind="bare"
            onClick={() => {
              setIsDropping(true);
            }}
          >
            Throw away
          </Button>
        ),
      })}
    >
      <QueryState query={sessions} errorTitle="Could not load the lift">
        {() =>
          session ? (
            <Container size="xs" px={0} w="100%">
              <Stack gap="md">
                {session.kind === 'lift' && (
                  <ViewSwitcher label="Sets" options={rounds} value={round} onChange={setRound} />
                )}
                <Session key={session.id} session={session} round={round} />
              </Stack>
            </Container>
          ) : (
            <LiftStart
              onStarted={(id) => {
                setSearch({ person: String(id) });
              }}
            />
          )
        }
      </QueryState>
      {session && (
        <ConfirmDialog
          opened={isDropping}
          title={session.kind === 'run' ? 'Throw this run away?' : 'Throw this lift away?'}
          confirmLabel="Throw away"
          kind="danger"
          onConfirm={() => {
            drop.mutate(session.id, {
              onSuccess: () => {
                void navigate('/fitness');
              },
            });
          }}
          onClose={() => {
            setIsDropping(false);
          }}
        >
          The sets are not kept.
        </ConfirmDialog>
      )}
    </Page>
  );
}

function Session({ session, round }: { session: FitnessSession; round: Round }) {
  const navigate = useNavigate();
  const finish = useFinishSession();
  const isRun = session.kind === 'run';
  const isAnyDone = isRun || session.lifts.some((lift) => lift.sets.some((set) => set.done));
  return (
    <>
      {isRun ? (
        <RunCard session={session} />
      ) : (
        session.lifts.map((lift) => (
          <LiftCard
            key={lift.name}
            session={session}
            lift={lift}
            round={round}
            count={session.lifts.length}
          />
        ))
      )}
      {!isRun && round === 'workout' && <SessionAddLift session={session} />}
      <div className={pick(classes, 'foot')}>
        <Button
          kind="primary"
          size="lg"
          fullWidth
          disabled={!isAnyDone}
          loading={finish.isPending}
          onClick={() => {
            finish.mutate(session.id, {
              onSuccess: () => {
                void navigate('/fitness');
              },
            });
          }}
        >
          Finish
        </Button>
      </div>
    </>
  );
}

function LiftCard({
  session,
  lift,
  round,
  count,
}: {
  session: FitnessSession;
  lift: FitnessSessionLift;
  round: Round;
  count: number;
}) {
  const unit = useWeightUnit();
  const strength = useStrength().data?.lifts.find(
    (each) => each.personId === session.personId && each.lift === lift.name,
  );
  const change = useChangeSessionSet();
  const add = useAddSessionSet();
  const remove = useRemoveSessionSet();
  const move = useMoveSessionLift();
  const drop = useRemoveSessionLift();
  const [open, setOpen] = useState<number>();
  const [removing, setRemoving] = useState<number>();
  const sets = setsOf(lift, round);
  if (sets.length === 0) return null;
  const next = nextSet(sets);
  const line = nextText(sets, unit);
  const shown = sets.find((set) => set.n === open);
  const shownAt = shown ? sets.indexOf(shown) + 1 : 0;
  const last = sets.at(-1);
  // Each hook keeps its error until it runs again, so a write that starts clears the others: the
  // card shows only the latest write's refusal.
  const writes = [change, add, remove, move, drop];
  const only = <T extends (typeof writes)[number]>(keep: T): T => {
    for (const each of writes) if (each !== keep) each.reset();
    return keep;
  };
  const failed = writes.find((each) => each.isError)?.error;
  return (
    <Panel kind="surface" p="md" component="section" aria-label={lift.name}>
      <Stack gap="md">
        <ListRow
          name={lift.name}
          {...(line && { secondLine: line })}
          value={
            <Group gap="xs" wrap="nowrap">
              <Badge tone="plain">{roundText(sets)}</Badge>
              {round === 'workout' && (
                <LiftMenu
                  lift={lift}
                  count={count}
                  onMove={(to) => {
                    only(move).mutate({ id: session.id, order: lift.order, to });
                  }}
                  onRemove={() => {
                    only(drop).mutate({ id: session.id, order: lift.order });
                  }}
                />
              )}
            </Group>
          }
        />
        <div className={pick(classes, 'sets')}>
          {sets.map((set, index) => (
            <div key={set.n} className={pick(classes, 'set')}>
              <PressRow
                className={pick(classes, 'circle')}
                data-state={set.done ? 'done' : 'open'}
                data-next={set === next ? '' : undefined}
                aria-label={setLabel(set, index + 1, unit)}
                aria-pressed={set.done}
                onClick={() => {
                  only(change).mutate({ id: session.id, n: set.n, set: tapped(set, sets) });
                }}
              >
                {set.seconds ? '✓' : String(set.reps ?? 0)}
              </PressRow>
              {set.tenths > 0 ? (
                <PressRow
                  className={pick(classes, 'weight')}
                  aria-label={`Plates for set ${String(index + 1)}`}
                  onClick={() => {
                    setOpen(set.n);
                  }}
                >
                  <Text size="sm" tone="quiet">
                    {tenthsText(set.tenths)}
                  </Text>
                </PressRow>
              ) : (
                <Text size="sm" tone="quiet">
                  Body
                </Text>
              )}
            </div>
          ))}
          {round === 'workout' && last && sets.length > 1 && (
            <div className={pick(classes, 'slot')}>
              <IconButton
                kind="quiet"
                label="Remove set"
                icon={IconMinus}
                isTouchSized
                loading={remove.isPending}
                onClick={() => {
                  if (remove.isPending) return;
                  if (last.done) setRemoving(last.n);
                  else only(remove).mutate({ id: session.id, n: last.n });
                }}
              />
            </div>
          )}
          {round === 'workout' && (
            <div className={pick(classes, 'slot')}>
              <IconButton
                kind="quiet"
                label="Add set"
                icon={IconPlus}
                isTouchSized
                loading={add.isPending}
                onClick={() => {
                  only(add).mutate({ id: session.id, name: lift.name });
                }}
              />
            </div>
          )}
        </div>
        <FailCallout error={failed} />
      </Stack>
      <ConfirmDialog
        opened={removing !== undefined}
        title="Remove set"
        confirmLabel="Remove"
        kind="danger"
        onConfirm={() => {
          if (removing !== undefined) only(remove).mutate({ id: session.id, n: removing });
          setRemoving(undefined);
        }}
        onClose={() => {
          setRemoving(undefined);
        }}
      >
        Its reps and weight are not kept.
      </ConfirmDialog>
      {shown && (
        <LiftWeight
          onClose={() => {
            setOpen(undefined);
          }}
          title={`${lift.name} · set ${String(shownAt)}`}
          reps={shown.seconds ? clockOfSeconds(shown.seconds) : `${String(shown.reps ?? 0)} reps`}
          sessionId={session.id}
          set={shown}
          unit={strength?.unit ?? unit}
          {...(strength && { stepTenths: strength.stepTenths })}
          recent={strength?.recent ?? []}
        />
      )}
    </Panel>
  );
}

// The quiet menu on a card: move the exercise, or take it out of the lift.
// An exercise is named by its place in the lift, which the server keeps.
function LiftMenu({
  lift,
  count,
  onMove,
  onRemove,
}: {
  lift: FitnessSessionLift;
  count: number;
  onMove: (to: number) => void;
  onRemove: () => void;
}) {
  const [isRemoving, setIsRemoving] = useState(false);
  return (
    <>
      <Menu position="bottom-end" shadow="md">
        <Menu.Target>
          <IconButton kind="ghost" label={`${lift.name} options`} icon={IconDots} />
        </Menu.Target>
        <Menu.Dropdown>
          <Menu.Item
            leftSection={<Icon of={IconArrowUp} />}
            disabled={lift.order <= 1}
            onClick={() => {
              onMove(lift.order - 1);
            }}
          >
            Move up
          </Menu.Item>
          <Menu.Item
            leftSection={<Icon of={IconArrowDown} />}
            disabled={lift.order >= count}
            onClick={() => {
              onMove(lift.order + 1);
            }}
          >
            Move down
          </Menu.Item>
          <Menu.Item
            leftSection={<Icon of={IconTrash} />}
            disabled={count <= 1}
            onClick={() => {
              setIsRemoving(true);
            }}
          >
            Remove exercise
          </Menu.Item>
        </Menu.Dropdown>
      </Menu>
      <ConfirmDialog
        opened={isRemoving}
        title={`Remove ${lift.name}?`}
        confirmLabel="Remove"
        kind="danger"
        onConfirm={() => {
          onRemove();
        }}
        onClose={() => {
          setIsRemoving(false);
        }}
      >
        Its sets are not kept.
      </ConfirmDialog>
    </>
  );
}
