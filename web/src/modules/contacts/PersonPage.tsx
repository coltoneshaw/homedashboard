import { IconChevronRight, IconPhone, IconSalad, IconUsers } from '@tabler/icons-react';
import { Box, Divider, Group, SimpleGrid, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { useState } from 'react';
import { useParams } from 'react-router';
import { monthName, shortDay } from '@/lib/dates';
import { Page, useNow, useShouldShowParentButtons } from '@/shared/board';
import { Button, Icon, MarkRow, Panel, PersonAvatar, PressRow, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { PeopleContact, PeopleTouch } from '@/lib/wire';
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

function PersonView({ person }: { person: PeopleContact }) {
  const { next, touch } = person;
  const isWall = useMediaQuery('(min-width: 90em)');
  const isPhone = useMediaQuery('(max-width: 36em)');
  const isSoon = next !== undefined && next.daysAway <= 1;
  return (
    <Stack gap="xl">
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
        {touch === undefined ? null : <TouchButtons id={person.id} />}
      </Group>
      {touch === undefined ? (
        <About person={person} />
      ) : (
        <SimpleGrid cols={{ base: 1, md: 2 }} spacing="lg">
          <KeepInTouch touch={touch} />
          <About person={person} />
        </SimpleGrid>
      )}
    </Stack>
  );
}

function TouchButtons({ id }: { id: number }) {
  const log = useLogTouch();
  return (
    <Group gap="md">
      <Button
        size="xl"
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
        kind="quiet"
        leftSection={<Icon of={IconUsers} />}
        loading={log.isPending}
        onClick={() => {
          log.mutate({ id, body: { kind: 'visit' } });
        }}
      >
        Saw them
      </Button>
    </Group>
  );
}

function KeepInTouch({ touch }: { touch: PeopleTouch }) {
  const { today } = useNow();
  const first = touch.weeks[0];
  return (
    <Panel kind="outlined" p="xl">
      <Stack gap="md" h="100%" justify="space-between">
        <Stack gap="xs">
          <Title order={4}>Keep in touch</Title>
          <Text kind="strong" size="xl">
            {touch.lastCalled === undefined
              ? 'No calls yet.'
              : `Last called ${agoWords(touch.lastCalled, today)}.`}
          </Text>
          {touch.everyWeeks === undefined ? null : (
            <Text size="lg" {...(touch.isLate && { tone: 'attention' as const })}>
              {rhythmWords(touch.everyWeeks)}
            </Text>
          )}
          <Text size="lg" tone="quiet">
            {touch.lastSaw === undefined
              ? 'No visits yet.'
              : `Last saw them ${shortDay(touch.lastSaw)}.`}
          </Text>
        </Stack>
        <Stack gap="xs">
          <MarkRow
            variant="pills"
            label="Weeks with a call or a visit"
            marks={touch.weeks.map((week) => ({
              label: '',
              state: week.isTouched ? ('done' as const) : ('open' as const),
            }))}
          />
          <Group justify="space-between">
            <Text size="md" tone="quiet">
              {first === undefined ? '' : monthName(first.start)}
            </Text>
            <Text size="md" tone="quiet">
              Now
            </Text>
          </Group>
        </Stack>
      </Stack>
    </Panel>
  );
}

function About({ person }: { person: PeopleContact }) {
  const { today } = useNow();
  const [isOpen, setIsOpen] = useState(false);
  const dates = person.dates
    .map((date) => ({ date, coming: comingOf(date, today) }))
    .toSorted((a, b) => a.coming.daysAway - b.coming.daysAway);
  const isEmpty =
    dates.length === 0 && person.likes === undefined && person.allergies === undefined;
  return (
    <Panel kind="outlined" p="xl">
      <Stack gap="lg">
        <Title order={4}>About</Title>
        {person.likes === undefined ? null : (
          <Group gap="sm" wrap="nowrap" align="flex-start">
            <Icon of={IconSalad} />
            <Stack gap={0}>
              <Text size="lg">Likes {person.likes}</Text>
              {person.allergies === undefined ? null : (
                <Text size="lg" kind="strong">
                  No {person.allergies}
                </Text>
              )}
            </Stack>
          </Group>
        )}
        {person.likes === undefined && person.allergies !== undefined ? (
          <Text size="lg" kind="strong">
            No {person.allergies}
          </Text>
        ) : null}
        {dates.map(({ date, coming }) => (
          <Group key={date.id} gap="sm" wrap="nowrap" align="flex-start">
            <Icon of={KIND_ICONS[date.kind]} />
            <Stack gap={0}>
              <Text size="lg">
                {kindWords(date)} {dayWords(date)}
              </Text>
              <Text size="md" tone="quiet">
                {comingWords(coming.daysAway, ageWords(date.kind, coming.years))}
              </Text>
            </Stack>
          </Group>
        ))}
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
                <Text size="lg">Details</Text>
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
