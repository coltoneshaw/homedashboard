import { Group, Stack, UnstyledButton } from '@mantine/core';
import { useNavigate } from 'react-router';
import { useFamily, useNow, useOpenSheet, MoreForParentsLine, WidgetTile } from '@/shared/board';
import { Badge, datePictures, FaceRow, FitList, Icon, pick, Text, Title } from '@/shared/ds';
import type { DayItem, PersonDay } from '@/lib/wire';
import { usePersonDay } from './api/usePersonDay';
import classes from './MyDay.module.css';
import { clockOf, nextOf, slotsOf, stateOf, timeOf } from './personDay';
import type { Slot } from './personDay';

/**
Where each module's link opens. A module never imports another, so the
sheets are named by id, as the platform opens them.
*/
const SHEETS = { calendar: 'calendar.full', meals: 'meals.dinner' } as const;

const isEmptyDay = (day: PersonDay) => day.items.length === 0 && !day.isMoreForParents;

/**
Who an item is for, as faces, by the people it names.
*/
function Faces({ item }: { item: DayItem }) {
  const { people } = useFamily();
  const named = people.filter((person) => item.personIds.includes(person.id));
  return named.length === 0 ? null : <FaceRow people={named} />;
}

/**
What a dinner says of who cooks: "You cook" for the person it is for, or the
cook's name.
*/
function CookLine({ item }: { item: DayItem }) {
  const { people } = useFamily();
  if (item.isCook) return <Text>You cook</Text>;
  const cook = people.find((person) => person.id === item.cookPersonId);
  return cook ? <Text>{cook.name} cooks</Text> : null;
}

function Row({
  slot,
  now,
  isNext,
  isBig,
}: {
  slot: Slot;
  now: number;
  isNext: boolean;
  isBig: boolean;
}) {
  const { open } = useOpenSheet();
  const navigate = useNavigate();
  const state = stateOf(slot, now);
  const { item } = slot;
  const { link, page } = item;
  const body = (
    <Group gap="md" wrap="nowrap" justify="space-between" w="100%">
      <Stack gap={0} {...(state === 'past' ? { c: 'dimmed' } : {})}>
        <Group gap="xs" wrap="nowrap">
          <Text size={isBig ? 'xl' : 'lg'} kind="strong">
            {item.title}
          </Text>
          {item.kind === 'event' || item.kind === 'dinner' ? null : (
            <Icon
              of={datePictures[item.kind === 'special_date' ? 'special' : item.kind]}
              size="md"
            />
          )}
        </Group>
        <Text size={isBig ? 'lg' : 'md'}>{timeOf(slot)}</Text>
        {item.kind === 'dinner' ? <CookLine item={item} /> : null}
      </Stack>
      <Group gap="xs" wrap="nowrap">
        <Faces item={item} />
        {state === 'now' ? <Badge size="lg">Now</Badge> : null}
        {isNext ? (
          <Badge size="lg" tone="family">
            Next
          </Badge>
        ) : null}
      </Group>
    </Group>
  );
  // A date another page put on the day opens that page, as the server named it.
  if (page !== undefined) {
    return (
      <UnstyledButton
        w="100%"
        onClick={() => {
          void navigate(page);
        }}
      >
        {body}
      </UnstyledButton>
    );
  }
  if (link === undefined) return body;
  return (
    <UnstyledButton
      w="100%"
      onClick={() => {
        open(SHEETS[link.module], link.id);
      }}
    >
      {body}
    </UnstyledButton>
  );
}

/**
One person's day, all-day things first and then by the clock. What is over
is quiet, and what is happening now and what comes next are marked. A kid
gets bigger rows.
*/
export function MyDay({ personId, isBig }: { personId: number; isBig: boolean }) {
  const now = useNow();
  const query = usePersonDay(personId);
  const { open } = useOpenSheet();
  return (
    <WidgetTile
      label="My day"
      hint={now.date}
      query={query}
      isEmpty={isEmptyDay}
      emptyTitle="Nothing today"
    >
      {(day) => {
        const slots = slotsOf(day.items, day.date, now.timezone);
        const next = nextOf(slots, now.minutes);
        // The list cuts from its end, so what is over comes off the front: what is next stays in view.
        const ahead = slots.filter((slot) => stateOf(slot, now.minutes) !== 'past');
        const shown = ahead.length > 0 ? ahead : slots;
        const earlier = slots.length - shown.length;
        return (
          <>
            <FitList
              label="My day"
              noun="things today"
              singular="thing today"
              items={shown}
              keyOf={(slot) => slot.item.id}
              onMore={() => {
                open(SHEETS.calendar);
              }}
            >
              {(slot) => <Row slot={slot} now={now.minutes} isNext={slot === next} isBig={isBig} />}
            </FitList>
            {earlier > 0 ? (
              <Text tone="quiet" flex="none">{`${String(earlier)} earlier`}</Text>
            ) : null}
            <MoreForParentsLine isMore={day.isMoreForParents} />
          </>
        );
      }}
    </WidgetTile>
  );
}

/**
The kid tile: the very next thing today, in the biggest type on the screen.
*/
export function WhatsNext({ personId }: { personId: number }) {
  const now = useNow();
  const query = usePersonDay(personId);
  return (
    <WidgetTile label="What's next" emphasis="lead" query={query}>
      {(day) => {
        const next = nextOf(slotsOf(day.items, day.date, now.timezone), now.minutes);
        return (
          <Stack gap={0} flex={1} mih={0} justify="center">
            <Title order={1} lineClamp={2} className={pick(classes, 'huge')}>
              {next ? next.item.title : 'No more events'}
            </Title>
            <Title order={2}>
              {next ? `at ${clockOf(next.start)}` : 'Nothing else on the calendar'}
            </Title>
            <MoreForParentsLine isMore={day.isMoreForParents} />
          </Stack>
        );
      }}
    </WidgetTile>
  );
}
