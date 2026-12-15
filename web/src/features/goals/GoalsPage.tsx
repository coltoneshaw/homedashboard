import { Badge, Button, Group, Stack, Text, Title } from '@mantine/core';
import { IconLayoutDashboard, IconLock } from '@tabler/icons-react';
import { useState } from 'react';
import { useNavigate, useParams } from 'react-router';
import {
  displaysFor,
  goalTypeOf,
  GoalCard,
  GoalDrawing,
  GoalForm,
  GoalSettings,
  GoalSheet,
  GoalStatus,
  goalStanding,
  Notice,
  PageBar,
  samplePeople,
  SchemeToggle,
  Tile,
  TileGrid,
  WallScreen,
} from '@/shared/ds';
import type { GoalDisplay, GoalProgress, GoalSize } from '@/shared/ds';
import { goalLinks, linkOf } from './goalLinks';
import { pillars, sampleYear } from './goalsFixtures';
import type { Goal } from './goalsFixtures';
import { logLabel, useGoals } from './goalsStore';
import { startingProgress } from './newGoal';

/**
The tile shape a goal gets until the family picks one, from what its drawing needs.
*/
function shapeOf(progress: GoalProgress): GoalSize {
  if (progress.kind === 'plan') return 'large';
  if (progress.kind === 'group') return 'tall';
  if (progress.kind === 'time') return 'wide';
  if (progress.kind === 'rhythm' && progress.marks.length > 7) return 'wide';
  return 'square';
}

const ownersOf = (goal: Goal) => samplePeople.filter((person) => goal.ownerIds.includes(person.id));
const hasHistory = (goal: Goal) => goal.history !== undefined && goal.history.length > 1;
const displayOf = (goal: Goal): GoalDisplay =>
  goal.display ?? displaysFor(goal.progress, hasHistory(goal))[0] ?? 'number';

/**
Drawings that already say where the goal stands, so the tile needs no line of words as well.
*/
const saysItself: ReadonlySet<GoalDisplay> = new Set(['ring', 'number', 'trend']);

/**
The Goals screen, drafted on the family's plan. The main page shows the
goals the family chose to put there, each a tile whose size and drawing are
its own settings. A face in the dock shows that person's goals. A tap opens
a goal full screen. "Arrange" lets a parent drag tiles into a new order,
drag a corner to resize, and take goals off the page or put them back.
Goals last only while the app is open until the Goals endpoints exist.
*/
export function GoalsPage() {
  const navigate = useNavigate();
  const { personId } = useParams();
  const { goals, add, update, remove, configure, moveBefore, log } = useGoals();
  const [openId, setOpenId] = useState<string>();
  const [isAdding, setIsAdding] = useState(false);
  const [editingId, setEditingId] = useState<string>();
  const [isArranging, setIsArranging] = useState(false);
  const [draggedId, setDraggedId] = useState<string>();

  const person = samplePeople.find((candidate) => String(candidate.id) === personId);
  const onWall = goals.filter((goal) => goal.isParentsOnly !== true);
  const shown = onWall.filter(
    person ? (goal) => goal.ownerIds.includes(person.id) : (goal) => goal.isOnHome === true,
  );
  const offPage = person ? [] : onWall.filter((goal) => goal.isOnHome !== true);
  const kept = goals.filter(
    (goal) => goal.isParentsOnly === true && (!person || goal.ownerIds.includes(person.id)),
  ).length;
  const groups = goals
    .filter((goal) => goal.progress.kind === 'group')
    .map((goal) => ({ id: goal.id, title: goal.title }));
  const open = goals.find((goal) => goal.id === openId);
  const editing = goals.find((goal) => goal.id === editingId);
  const openLink = linkOf(open?.linkId);
  const openLabel = open && !openLink ? logLabel(open.progress) : undefined;
  const groupOf = (goal: Goal) => groups.find((group) => group.id === goal.parentId)?.title;

  const settingsFor = (goal: Goal) => (
    <GoalSettings
      title={goal.title}
      size={goal.size ?? shapeOf(goal.progress)}
      display={displayOf(goal)}
      displays={displaysFor(goal.progress, hasHistory(goal))}
      isOnHome={goal.isOnHome === true}
      isParentsOnly={goal.isParentsOnly === true}
      {...(goal.progress.kind === 'group' ? {} : { groups })}
      {...(goal.parentId ? { groupId: goal.parentId } : {})}
      links={goalLinks.filter((link) => link.type === goalTypeOf(goal.progress))}
      {...(goal.linkId ? { linkId: goal.linkId } : {})}
      onChange={(change) => {
        configure(goal.id, change);
      }}
    />
  );

  const card = (goal: Goal, index: number, list: readonly Goal[]) => {
    const owners = ownersOf(goal);
    const [only] = owners;
    const before = list[index - 1];
    const after = list[index + 1];
    return (
      <GoalCard
        key={goal.id}
        title={goal.title}
        pillar={goal.pillar}
        owners={owners}
        status={goal.status}
        {...(saysItself.has(displayOf(goal)) ? {} : { standing: goalStanding(goal.progress) })}
        size={goal.size ?? shapeOf(goal.progress)}
        settings={settingsFor(goal)}
        onOpen={() => {
          setOpenId(goal.id);
        }}
        {...(isArranging
          ? {
              arranging: {
                ...(before && {
                  onBack: () => {
                    moveBefore(goal.id, before.id);
                  },
                }),
                ...(after && {
                  onForward: () => {
                    moveBefore(goal.id, list[index + 2]?.id);
                  },
                }),
                onResize: (size: GoalSize) => {
                  configure(goal.id, { size });
                },
                drag: {
                  draggable: true,
                  onDragStart: () => {
                    setDraggedId(goal.id);
                  },
                  onDragOver: (event) => {
                    event.preventDefault();
                  },
                  onDrop: () => {
                    if (draggedId) moveBefore(draggedId, goal.id);
                    setDraggedId(undefined);
                  },
                  onDragEnd: () => {
                    setDraggedId(undefined);
                  },
                },
              },
            }
          : {})}
      >
        <GoalDrawing
          progress={goal.progress}
          label={goal.title}
          isFilling
          display={displayOf(goal)}
          {...(goal.history ? { history: goal.history } : {})}
          {...(only && owners.length === 1 ? { color: only.color } : {})}
        />
      </GoalCard>
    );
  };

  const openGroup = open ? groupOf(open) : undefined;
  const under = open ? goals.filter((goal) => goal.parentId === open.id) : [];

  return (
    <WallScreen
      active="/goals"
      people={samplePeople}
      faces={{
        href: (id) => (person?.id === id ? '/goals' : `/goals/${id}`),
        label: (name) => `${name}'s goals`,
        ...(person && { activeId: person.id }),
      }}
      header={
        <PageBar
          title={
            person ? `${person.name}'s goals · ${sampleYear.year}` : `Goals · ${sampleYear.year}`
          }
          {...(person
            ? {
                onBack: () => {
                  void navigate('/goals');
                },
              }
            : {})}
          actions={
            <>
              <Badge variant="default" size="lg" visibleFrom="md">
                Draft until the retreat
              </Badge>
              <Button
                variant={isArranging ? 'filled' : 'default'}
                aria-pressed={isArranging}
                leftSection={<IconLayoutDashboard aria-hidden />}
                onClick={() => {
                  setIsArranging((previous) => !previous);
                }}
              >
                {isArranging ? 'Done arranging' : 'Arrange'}
              </Button>
              <Button
                variant="default"
                onClick={() => {
                  void navigate('/goals/year');
                }}
              >
                Our year
              </Button>
              <Button
                variant="default"
                onClick={() => {
                  void navigate('/goals/reset');
                }}
              >
                Sunday reset
              </Button>
              <Button
                color="sun"
                onClick={() => {
                  setIsAdding(true);
                }}
              >
                Add a goal
              </Button>
              <SchemeToggle />
            </>
          }
        />
      }
    >
      {isArranging ? (
        <Text fw={700}>
          Drag a goal to move it, drag its corner to resize it, or use the arrows. The sliders
          button changes how it is drawn and takes it off this page.
        </Text>
      ) : null}
      <TileGrid columns={{ base: 1, sm: 2, md: 3, xl: 4 }} wallColumns={6} rows="fixed">
        {person ? null : (
          <Tile
            tone="dark"
            label={`Our word for ${sampleYear.year}`}
            isRaised
            size="wide"
            onOpen={() => {
              void navigate('/goals/year');
            }}
          >
            <Stack gap="xs">
              <Title order={2}>{sampleYear.word}</Title>
              <Text lineClamp={3}>{sampleYear.question}</Text>
            </Stack>
          </Tile>
        )}
        {shown.map((goal, index) => card(goal, index, shown))}
        {kept > 0 ? (
          <Tile tone="quiet" label="Behind the parent PIN">
            <Text fw={700}>
              {kept === 1 ? '1 goal kept for the parents' : `${kept} goals kept for the parents`}
            </Text>
            <Button
              variant="default"
              mt="auto"
              leftSection={<IconLock aria-hidden />}
              onClick={() => {
                void navigate('/money');
              }}
            >
              Open Money
            </Button>
          </Tile>
        ) : null}
        {isArranging && offPage.length > 0 ? (
          <Tile tone="empty" label="Not on this page" hint="Tap to put one back" size="wide">
            <Group gap="xs">
              {offPage.map((goal) => (
                <Button
                  key={goal.id}
                  variant="default"
                  size="compact-sm"
                  aria-label={`Put ${goal.title} on this page`}
                  onClick={() => {
                    configure(goal.id, { isOnHome: true });
                  }}
                >
                  {goal.title}
                </Button>
              ))}
            </Group>
          </Tile>
        ) : null}
      </TileGrid>
      {kept === 0 && shown.length === 0 ? (
        <Notice
          kind="empty"
          title={person ? `${person.name} has no goals yet` : 'No goals on the main page yet'}
        />
      ) : null}

      <GoalSheet
        {...(open
          ? {
              goal: {
                ...open,
                owners: ownersOf(open),
                display: displayOf(open),
                ...(openGroup !== undefined && { group: openGroup }),
                ...(openLink && { follows: openLink }),
              },
              settings: settingsFor(open),
            }
          : {})}
        {...(open?.progress.kind === 'group'
          ? {
              parts: (
                <Stack gap="sm">
                  {under
                    .filter((goal) => goal.isParentsOnly !== true)
                    .map((goal) => (
                      <Group key={goal.id} justify="space-between" wrap="nowrap" gap="sm">
                        <Stack gap={0}>
                          <Text fw={700} lineClamp={1}>
                            {goal.title}
                          </Text>
                          <Text size="sm" c="dimmed">
                            {goalStanding(goal.progress)}
                          </Text>
                        </Stack>
                        <Group gap="xs" wrap="nowrap">
                          <GoalStatus status={goal.status} />
                          <Button
                            variant="default"
                            size="compact-md"
                            aria-label={`Open ${goal.title} from the group`}
                            onClick={() => {
                              setOpenId(goal.id);
                            }}
                          >
                            Open
                          </Button>
                        </Group>
                      </Group>
                    ))}
                  {under.length === 0 ? (
                    <Text c="dimmed">
                      Nothing sits under this yet. Open a goal and choose this one under &quot;Sits
                      under&quot;.
                    </Text>
                  ) : null}
                </Stack>
              ),
            }
          : {})}
        {...(openLabel === undefined ? {} : { logLabel: openLabel })}
        onLog={() => {
          if (open) log(open.id);
        }}
        onEdit={() => {
          setEditingId(openId);
        }}
        onRemove={() => {
          if (open) remove(open.id);
          setOpenId(undefined);
        }}
        onClose={() => {
          setOpenId(undefined);
        }}
      />

      <GoalForm
        isOpen={isAdding || editing !== undefined}
        onClose={() => {
          setIsAdding(false);
          setEditingId(undefined);
        }}
        people={samplePeople}
        pillars={pillars}
        links={goalLinks}
        {...(editing ? { editing } : {})}
        {...(person ? { startOwnerIds: [person.id] } : {})}
        onSave={(values) => {
          const { title, pillar, ownerIds, status, due, why, linkId } = values;
          const details = { title, pillar, ownerIds, ...(due && { due }), ...(why && { why }) };
          if (editing) update(editing.id, { ...details, status });
          else
            add({
              ...details,
              status: 'on-track',
              // A new goal shows where it was made: on the main page, or on its owner's.
              isOnHome: !person,
              progress: startingProgress(values),
              ...(linkId && { linkId }),
            });
          setIsAdding(false);
          setEditingId(undefined);
        }}
      />
    </WallScreen>
  );
}
