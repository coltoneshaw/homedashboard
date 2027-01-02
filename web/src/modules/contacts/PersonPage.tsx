import { IconChevronRight, IconGift, IconPhone, IconSalad, IconUsers } from '@tabler/icons-react';
import { Box, Divider, Group, SimpleGrid, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { useState } from 'react';
import { Link, useParams } from 'react-router';
import { monthName, shortDay } from '@/lib/dates';
import { Page, useNow, useShouldShowParentButtons } from '@/shared/board';
import {
  Button,
  Callout,
  Icon,
  MarkRow,
  Panel,
  PersonAvatar,
  PressRow,
  Text,
  TextLink,
  Title,
} from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { PeopleContact, PeopleProject, PeopleTouch } from '@/lib/wire';
import { AddGiftDialog, GiftIdeas } from './GiftIdeas';
import { DetailsDialog } from './DetailsDialog';
import { KIND_ICONS } from './kindIcons';
import { PersonForm } from './PersonForm';
import {
  agoWords,
  ageWords,
  comingOf,
  comingWords,
  dayWords,
  glanceWords,
  kindWords,
  projectWords,
  rhythmWords,
} from './peopleWords';
import { useLogTouch, usePerson } from './usePeople';

/**
A person's own page: a big face, their name, who they are and their next date;
for a parent Keep in touch with Called and Saw them; About with food and dates,
and the private part behind one row.
*/
export function PersonPage() {
  const id = Number(useParams()['id']);
  const person = usePerson(id);
  const canChange = useShouldShowParentButtons();
  const [isEditing, setIsEditing] = useState(false);
  return (
    <Page
      actions={
        canChange ? (
          <Button
            onClick={() => {
              setIsEditing(true);
            }}
          >
            Edit
          </Button>
        ) : undefined
      }
    >
      <QueryState query={person} errorTitle="Could not find this person">
        {(contact) => (
          <>
            <PersonView person={contact} />
            {isEditing ? (
              <PersonForm
                person={contact}
                opened
                onClose={() => {
                  setIsEditing(false);
                }}
              />
            ) : null}
          </>
        )}
      </QueryState>
    </Page>
  );
}

/**
A size in steps of the largest text size, for the wall; nothing on a smaller screen.
*/
function wallSize(isBig: boolean, steps: number): string | undefined {
  return isBig ? `calc(var(--mantine-font-size-xl) * ${String(steps)})` : undefined;
}

function fz(isBig: boolean, steps: number): object | { fz: string } {
  const size = wallSize(isBig, steps);
  return size === undefined ? {} : { fz: size };
}

function PersonView({ person }: { person: PeopleContact }) {
  const { next, touch } = person;
  const isWall = useMediaQuery('(min-width: 90em)');
  const isPhone = useMediaQuery('(max-width: 36em)');
  const isBig = useMediaQuery('(min-width: 100em)');
  const isSoon = next !== undefined && next.daysAway <= 1;
  const canChange = useShouldShowParentButtons();
  const [isGifting, setIsGifting] = useState(false);
  return (
    <Stack gap="xl" h="100%">
      <Group justify="space-between" align="center" gap="xl">
        <Group gap="xl" wrap="nowrap">
          <Box style={{ flexShrink: 0 }}>
            <PersonAvatar name={person.name} size={isWall ? 'huge' : 'xl'} />
          </Box>
          <Stack gap="xs">
            <Title order={isPhone ? 2 : 1}>{person.name}</Title>
            {person.who === undefined ? null : (
              <Text size="xl" tone="quiet">
                {person.who}
              </Text>
            )}
            {next === undefined ? null : (
              <Group gap="sm" wrap="nowrap">
                <Icon of={KIND_ICONS[next.kind]} tone={isSoon ? 'attention' : 'active'} />
                <Text kind="strong" size="xl" {...(isSoon && { tone: 'attention' as const })}>
                  {glanceWords(next)}
                </Text>
              </Group>
            )}
          </Stack>
        </Group>
        {touch === undefined && !canChange ? null : (
          <TouchButtons
            id={person.id}
            isBig={isBig}
            hasTouch={touch !== undefined}
            {...(canChange && {
              onGift: () => {
                setIsGifting(true);
              },
            })}
          />
        )}
      </Group>
      {touch === undefined ? (
        <SimpleGrid cols={{ base: 1, md: 2 }} spacing="lg" flex={1} mih={0}>
          <About person={person} isBig={isBig} />
          <GiftIdeas listId={person.giftListId} />
        </SimpleGrid>
      ) : (
        <SimpleGrid cols={{ base: 1, md: 2, xl: 3 }} spacing="lg" flex={1} mih={0}>
          <KeepInTouch touch={touch} isBig={isBig} />
          <About person={person} isBig={isBig} />
          <GiftIdeas listId={person.giftListId} />
        </SimpleGrid>
      )}
      {isGifting ? (
        <AddGiftDialog
          id={person.id}
          name={person.name}
          onClose={() => {
            setIsGifting(false);
          }}
        />
      ) : null}
    </Stack>
  );
}

function TouchButtons({
  id,
  isBig,
  hasTouch,
  onGift,
}: {
  id: number;
  isBig: boolean;
  hasTouch: boolean;
  onGift?: () => void;
}) {
  const log = useLogTouch();
  return (
    <Stack gap="sm" align="flex-end">
      <Group gap="md">
        {onGift === undefined ? null : (
          <Button
            size="xl"
            {...(isBig && { h: 'calc(var(--wall-touch) * 1.5)' })}
            kind="quiet"
            leftSection={<Icon of={IconGift} />}
            onClick={onGift}
          >
            Add gift idea
          </Button>
        )}
        {hasTouch ? (
          <>
            <Button
              size="xl"
              {...(isBig && { h: 'calc(var(--wall-touch) * 1.5)' })}
              kind="quiet"
              leftSection={<Icon of={IconPhone} />}
              loading={log.isPending}
              onClick={() => {
                log.mutate({ id, body: { kind: 'call' } });
              }}
            >
              Called
            </Button>
            <Button
              size="xl"
              {...(isBig && { h: 'calc(var(--wall-touch) * 1.5)' })}
              kind="quiet"
              leftSection={<Icon of={IconUsers} />}
              loading={log.isPending}
              onClick={() => {
                log.mutate({ id, body: { kind: 'visit' } });
              }}
            >
              Saw them
            </Button>
          </>
        ) : null}
      </Group>
      {log.error === null ? null : (
        <Callout kind="error" title="Not saved">
          {log.error.message}
        </Callout>
      )}
    </Stack>
  );
}

function KeepInTouch({ touch, isBig }: { touch: PeopleTouch; isBig: boolean }) {
  const { today } = useNow();
  const first = touch.weeks[0];
  return (
    <Panel kind="outlined" p="xl" h="100%">
      <Stack gap="md" h="100%" justify="space-between">
        <Stack gap="xs">
          <Title order={4} {...fz(isBig, 1.33)}>
            Keep in touch
          </Title>
          <Text kind="strong" size="xl" {...fz(isBig, 1.6)}>
            {touch.lastCalled === undefined
              ? 'No calls yet.'
              : `Last called ${agoWords(touch.lastCalled, today)}.`}
          </Text>
          {touch.everyWeeks === undefined ? null : (
            <Text
              size="lg"
              {...fz(isBig, 1.33)}
              {...(touch.isLate && { tone: 'attention' as const })}
            >
              {rhythmWords(touch.everyWeeks)}
            </Text>
          )}
          <Text size="lg" tone="quiet" {...fz(isBig, 1.33)}>
            {touch.lastSaw === undefined
              ? 'No visits yet.'
              : `Last saw them ${shortDay(touch.lastSaw)}.`}
          </Text>
        </Stack>
        <Stack gap="xs">
          <MarkRow
            variant="pills"
            {...(isBig && { pillHeight: wallSize(true, 5.8) ?? '' })}
            label="Weeks with a call or a visit"
            marks={touch.weeks.map((week) => ({
              label: '',
              state: week.isTouched ? ('done' as const) : ('open' as const),
            }))}
          />
          <Group justify="space-between">
            <Text size="md" tone="quiet" {...fz(isBig, 0.92)}>
              {first === undefined ? '' : monthName(first.start)}
            </Text>
            <Text size="md" tone="quiet" {...fz(isBig, 0.92)}>
              Now
            </Text>
          </Group>
        </Stack>
      </Stack>
    </Panel>
  );
}

function About({ person, isBig }: { person: PeopleContact; isBig: boolean }) {
  const { today } = useNow();
  const [isOpen, setIsOpen] = useState(false);
  const dates = person.dates
    .map((date) => ({ date, coming: comingOf(date, today) }))
    .toSorted((a, b) => a.coming.daysAway - b.coming.daysAway);
  const isEmpty =
    dates.length === 0 &&
    person.likes === undefined &&
    person.allergies === undefined &&
    (person.projects ?? []).length === 0;
  return (
    <Panel kind="outlined" p="xl" h="100%">
      <Stack gap="lg">
        <Title order={4} {...fz(isBig, 1.33)}>
          About
        </Title>
        {person.likes === undefined ? null : (
          <Group gap="sm" wrap="nowrap" align="flex-start">
            <Icon of={IconSalad} />
            <Stack gap={0}>
              <Text size="lg" {...fz(isBig, 1.33)}>
                Likes {person.likes}
              </Text>
              {person.allergies === undefined ? null : (
                <Text size="lg" kind="strong" {...fz(isBig, 1.33)}>
                  No {person.allergies}
                </Text>
              )}
            </Stack>
          </Group>
        )}
        {person.likes === undefined && person.allergies !== undefined ? (
          <Text size="lg" kind="strong" {...fz(isBig, 1.33)}>
            No {person.allergies}
          </Text>
        ) : null}
        {dates.map(({ date, coming }) => (
          <Group key={date.id} gap="sm" wrap="nowrap" align="flex-start">
            <Icon of={KIND_ICONS[date.kind]} />
            <Stack gap={0}>
              <Text size="lg" {...fz(isBig, 1.33)}>
                {kindWords(date)} {dayWords(date)}
              </Text>
              <Text size="md" tone="quiet" {...fz(isBig, 0.92)}>
                {comingWords(coming.daysAway, ageWords(date.kind, coming.years))}
              </Text>
            </Stack>
          </Group>
        ))}
        <ComingTo projects={person.projects ?? []} isBig={isBig} />
        {isEmpty ? <Text tone="quiet">Nothing yet</Text> : null}
        {person.details === undefined ? null : (
          <Box>
            <Divider mb="sm" />
            <PressRow
              w="100%"
              onClick={() => {
                setIsOpen(true);
              }}
            >
              <Group justify="space-between" wrap="nowrap">
                <Text size="lg" {...fz(isBig, 1.33)}>
                  Details
                </Text>
                <Icon of={IconChevronRight} />
              </Group>
            </PressRow>
          </Box>
        )}
      </Stack>
      {isOpen && person.details !== undefined ? (
        <DetailsDialog
          id={person.id}
          name={person.name}
          details={person.details}
          onClose={() => {
            setIsOpen(false);
          }}
        />
      ) : null}
    </Panel>
  );
}

/**
The most rows of projects shown; the rest are "+N more".
*/
const MOST_PROJECTS = 4;

/**
The projects they are coming to, as quiet rows that open the project; nothing
at all when there are none. Over ones come last and quieter.
*/
function ComingTo({ projects, isBig }: { projects: PeopleProject[]; isBig: boolean }) {
  if (projects.length === 0) return null;
  const shown = projects.slice(0, MOST_PROJECTS);
  const more = projects.length - shown.length;
  return (
    <Box>
      <Divider mb="sm" />
      <Stack gap="xs">
        <Text size="md" tone="quiet" {...fz(isBig, 0.92)}>
          Coming to
        </Text>
        {shown.map((project) => (
          <Text
            key={project.projectId}
            size="lg"
            {...fz(isBig, 1.33)}
            {...(project.isOver && { tone: 'quiet' as const })}
          >
            <TextLink component={Link} to={project.page} kind="plain" isStandalone>
              {projectWords(project)}
            </TextLink>
          </Text>
        ))}
        {more > 0 ? (
          <Text size="md" tone="quiet" {...fz(isBig, 0.92)}>
            +{more} more
          </Text>
        ) : null}
      </Stack>
    </Box>
  );
}
