import { Box, Group, SimpleGrid, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { IconChevronDown, IconChevronRight } from '@tabler/icons-react';
import { useState, type ReactNode } from 'react';
import type { FitnessNext, FitnessNextLift, FitnessRegular } from '@/lib/wire';
import { useFamily, useNow, useSession, type FamilyPerson } from '@/shared/board';
import {
  Badge,
  Button,
  FailCallout,
  Icon,
  ListRow,
  Panel,
  PersonAvatar,
  RowList,
  Text,
} from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useWeightUnit } from './fitnessSettings';
import { milesText } from './fitnessWords';
import { setsText, weightText, whenText } from './nextSessions';
import { useFitnessComing, useFitnessNextRegular } from './useFitnessNext';
import { useFitnessRegulars, useStartSession } from './useFitnessSessions';

interface LiftStartProperties {
  /**
  Called with the person whose lift was started.
  */
  onStarted: (personId: number) => void;
}

/**
What a lift starts from, for each parent: the planned lift first, filled with
each next weight, then their other lifts, then a blank one. A signed-in
parent sees their own first and the other folded under; the wall shows both.
*/
export function LiftStart({ onStarted }: LiftStartProperties) {
  const { people } = useFamily();
  const session = useSession();
  const regulars = useFitnessRegulars();
  const parents = people.filter((person) => !person.isKid);
  const me = parents.find((person) => person.id === session.data?.personId);
  const others = parents.filter((person) => person.id !== me?.id);
  // A phone shows the signed-in parent whole and folds the other; a wider screen shows both.
  const isPhone = useIsPhone();
  return (
    <QueryState query={regulars} errorTitle="Could not load the lifts">
      {(data) => {
        const panel = (person: FamilyPerson) => (
          <PersonStart
            key={person.id}
            person={person}
            regulars={data.regulars.filter((each) => each.personId === person.id)}
            onStarted={onStarted}
          />
        );
        if (me && isPhone) {
          return (
            <Stack gap="lg" w="100%">
              {panel(me)}
              {others.map((person) => (
                <Folded key={person.id} person={person}>
                  {panel(person)}
                </Folded>
              ))}
            </Stack>
          );
        }
        return (
          <SimpleGrid cols={{ base: 1, md: 2 }} spacing="xl" w="100%">
            {(me ? [me, ...others] : parents).map((person) => panel(person))}
          </SimpleGrid>
        );
      }}
    </QueryState>
  );
}

/**
Phone width: the same break as the board's phone layout.
*/
function useIsPhone(): boolean {
  return useMediaQuery('(max-width: 47.99em)', false);
}

interface FoldedProperties {
  person: FamilyPerson;
  children: ReactNode;
}

/**
The other parent on a phone: a row with their face that opens their lifts.
*/
function Folded({ person, children }: FoldedProperties) {
  const [isOpen, setIsOpen] = useState(false);
  return (
    <Stack gap="sm">
      <RowList label={person.name}>
        <ListRow
          name={person.name}
          lead={<PersonAvatar name={person.name} color={person.color} size="md" />}
          value={<Icon of={isOpen ? IconChevronDown : IconChevronRight} tone="quiet" />}
          onOpen={() => {
            setIsOpen((was) => !was);
          }}
        />
      </RowList>
      {isOpen && children}
    </Stack>
  );
}

interface PersonStartProperties {
  person: FamilyPerson;
  regulars: readonly FitnessRegular[];
  onStarted: (personId: number) => void;
}

function PersonStart({ person, regulars, onStarted }: PersonStartProperties) {
  const coming = useFitnessComing(person.id);
  const start = useStartSession();
  const planned = coming.data?.sessions.find(
    (each) => each.kind === 'lift' && each.isPlanned && each.regularId !== undefined,
  );
  const others = regulars.filter((each) => each.id !== planned?.regularId);
  const begin = (regularId?: number) => {
    // One start at a time: a second tap would only meet a 409.
    if (start.isPending) {
      return;
    }
    start.mutate(
      regularId === undefined
        ? { personId: person.id, title: 'Lift' }
        : { personId: person.id, regularId },
      {
        onSuccess: () => {
          onStarted(person.id);
        },
      },
    );
  };
  return (
    <Panel kind="outlined" p="lg">
      <Stack gap="md">
        <Group gap="sm" wrap="nowrap">
          <PersonAvatar name={person.name} color={person.color} size="md" />
          <Text kind="strong">{person.name}</Text>
        </Group>
        <FailCallout error={start.error} />
        {planned && (
          <PlannedCard
            planned={planned}
            isStarting={start.isPending}
            onStart={() => {
              begin(planned.regularId);
            }}
          />
        )}
        <RowList label={`Other workouts for ${person.name}`} isRuled>
          {others.map((regular) =>
            regular.kind === 'run' ? (
              <ListRow
                key={regular.id}
                name={regular.name}
                {...(regular.plannedHundredthMiles !== undefined && {
                  secondLine: `${milesText(regular.plannedHundredthMiles)} mi`,
                })}
                onOpen={() => {
                  begin(regular.id);
                }}
              />
            ) : (
              <RegularRow
                key={regular.id}
                personId={person.id}
                regular={regular}
                onOpen={() => {
                  begin(regular.id);
                }}
              />
            ),
          )}
          <ListRow
            name="Blank lift"
            onOpen={() => {
              begin();
            }}
          />
        </RowList>
      </Stack>
    </Panel>
  );
}

interface PlannedCardProperties {
  planned: FitnessNext;
  isStarting: boolean;
  onStart: () => void;
}

function PlannedCard({ planned, isStarting, onStart }: PlannedCardProperties) {
  const { today } = useNow();
  const unit = useWeightUnit();
  const isPhone = useIsPhone();
  // The wall reads the lift lines at its body size; a phone keeps its own.
  const size = isPhone ? {} : { size: 'lg' as const };
  const name = planned.name ?? 'Lift';
  return (
    <Panel kind="fill" p="md">
      <Stack gap="sm">
        <Group justify="space-between" wrap="nowrap">
          <Text kind="strong">{name}</Text>
          <Badge tone="strong">{whenText(planned.day, today)}</Badge>
        </Group>
        <Stack gap="xs" role="list" aria-label={`${name} lifts`}>
          {planned.lifts.map((lift) => (
            <Group
              key={lift.exercise}
              justify="space-between"
              align="flex-start"
              wrap="nowrap"
              role="listitem"
            >
              <Box miw={0}>
                <Text {...size} truncate="end">
                  {lift.exercise}
                </Text>
                {lift.warmups > 0 && (
                  <Text size="sm" tone="quiet">
                    {warmupsText(lift.warmups)}
                  </Text>
                )}
              </Box>
              <Text {...size} tone="quiet">
                {plannedText(lift, unit)}
              </Text>
            </Group>
          ))}
        </Stack>
        <Group justify="flex-end">
          <Button size="lg" fullWidth={isPhone} onClick={onStart} loading={isStarting}>
            Start
          </Button>
        </Group>
      </Stack>
    </Panel>
  );
}

interface RegularRowProperties {
  personId: number;
  regular: FitnessRegular;
  onOpen: () => void;
}

function RegularRow({ personId, regular, onOpen }: RegularRowProperties) {
  const next = useFitnessNextRegular(personId, regular.id);
  const unit = useWeightUnit();
  const lifts = next.data?.lifts;
  return (
    <ListRow
      name={regular.name}
      secondLine={
        lifts
          ? lifts.map((lift) => `${lift.exercise} ${loadText(lift, unit)}`).join(' · ')
          : regular.lifts.map((lift) => lift.exercise).join(' · ')
      }
      onOpen={onOpen}
    />
  );
}

/**
A held lift with no weight on it, such as a plank.
*/
function isHeld(lift: FitnessNextLift): boolean {
  return lift.seconds !== undefined && lift.tenths === 0;
}

/**
"250 lb", "Body", or "60 s" for a held lift.
*/
function loadText(lift: FitnessNextLift, unit: string): string {
  if (isHeld(lift)) return `${String(lift.seconds)} s`;
  return lift.tenths === 0 ? 'Body' : `${weightText(lift.tenths)} ${unit}`;
}

/**
warmupsText says how many warmup sets come before a lift's work sets.
*/
function warmupsText(count: number): string {
  return count === 1 ? '1 warmup' : `${String(count)} warmups`;
}

/**
plannedText is a planned lift's sets and load, such as
"3 x 5  250 lb", or "3 x 60 s" for a held lift with no weight.
*/
function plannedText(lift: FitnessNextLift, unit: string): string {
  return isHeld(lift) ? setsText(lift) : `${setsText(lift)}  ${loadText(lift, unit)}`;
}
