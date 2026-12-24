import { IconChevronLeft, IconChevronRight } from '@tabler/icons-react';
import { Box, Group, SimpleGrid, Stack } from '@mantine/core';
import { useFamily, useNow } from '@/shared/board';
import { Button, IconButton, PersonAvatar, Text, Tile } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { addDays, monthDay, weekdayName } from '@/lib/dates';
import type { ChoreTripDay, ChoreWeekJob } from '@/lib/wire';
import { useChoreTripWeek } from '../api/useChoreTripWeek';
import { useWeekStep } from './useWeekStep';
import classes from './WeekStrip.module.css';

type Face = { name: string; color: string } | undefined;

function JobLine({ job, whoIs }: { job: ChoreWeekJob; whoIs: (id: number | undefined) => Face }) {
  const doer = whoIs(job.doerId);
  const owner = whoIs(job.ownerId);
  let note: string | undefined;
  if (job.isExcused) note = 'Excused';
  else if (job.isHandedOver) note = owner ? `Handed over from ${owner.name}` : 'Handed over';
  else if (doer === undefined) note = 'Not taken';
  return (
    <Group gap="xs" wrap="nowrap" align="flex-start" role="listitem">
      {doer ? <PersonAvatar name={doer.name} color={doer.color} size="sm" /> : null}
      <Stack gap={0} miw={0}>
        <Text kind="strong">{doer ? `${job.title}, ${doer.name}` : job.title}</Text>
        {note ? (
          <Text size="sm" tone="quiet">
            {note}
          </Text>
        ) : null}
      </Stack>
    </Group>
  );
}

function Day({
  day,
  whoIs,
  isToday,
}: {
  day: ChoreTripDay;
  whoIs: (id: number | undefined) => Face;
  isToday: boolean;
}) {
  const away = day.away.map((id) => whoIs(id)).filter((one): one is NonNullable<Face> => !!one);
  return (
    <Box
      className={classes['day']}
      role="group"
      aria-label={`${weekdayName(day.day)} ${monthDay(day.day)}`}
    >
      <Text kind="label">{`${weekdayName(day.day).slice(0, 3)} ${monthDay(day.day)}${isToday ? ', today' : ''}`}</Text>
      {away.length > 0 ? (
        <Group gap="xs" wrap="wrap" role="list" aria-label="Away">
          {away.map((one) => (
            <Group key={one.name} gap="xs" wrap="nowrap" role="listitem">
              <PersonAvatar name={one.name} color={one.color} size="sm" />
              <Text size="sm">{`${one.name} is away`}</Text>
            </Group>
          ))}
        </Group>
      ) : null}
      {day.jobs.length === 0 ? (
        <Text size="sm" tone="quiet">
          No jobs
        </Text>
      ) : (
        <Stack gap="xs" role="list" aria-label="Jobs">
          {day.jobs.map((job) => (
            <JobLine key={job.jobId} job={job} whoIs={whoIs} />
          ))}
        </Stack>
      )}
    </Box>
  );
}

/**
The week strip on the Travel page: for each day who is away and who does which job after trips, with what stand-ins pick up over the week. Earlier and Later step by week.
*/
export function WeekStrip() {
  const { today } = useNow();
  const { people } = useFamily();
  const [steps, setSteps] = useWeekStep();
  const week = useChoreTripWeek(addDays(today, steps * 7));
  const whoIs = (id: number | undefined): Face => {
    const person = id === undefined ? undefined : people.find((one) => one.id === id);
    return person ? { name: person.name, color: person.color } : undefined;
  };
  return (
    <Tile
      label="Week by week"
      h="auto"
      actions={
        <Group gap="xs" wrap="nowrap">
          <IconButton
            kind="soft"
            isTouchSized
            icon={IconChevronLeft}
            label="Earlier week"
            onClick={() => {
              setSteps(steps - 1);
            }}
          />
          {steps === 0 ? null : (
            <Button
              kind="quiet"
              onClick={() => {
                setSteps(0);
              }}
            >
              This week
            </Button>
          )}
          <IconButton
            kind="soft"
            isTouchSized
            icon={IconChevronRight}
            label="Later week"
            onClick={() => {
              setSteps(steps + 1);
            }}
          />
        </Group>
      }
    >
      <QueryState query={week} errorTitle="Could not load the week">
        {({ days, extra }) => (
          <Stack gap="md">
            <SimpleGrid cols={{ base: 1, xs: 2, md: 4, xl: 7 }} spacing="sm">
              {days.map((day) => (
                <Day key={day.day} day={day} whoIs={whoIs} isToday={day.day === today} />
              ))}
            </SimpleGrid>
            {extra.length === 0 ? null : (
              <Stack gap="xs" role="list" aria-label="Picked up for someone away">
                {extra.map((one) => (
                  <Text key={one.personId} role="listitem">
                    {`${whoIs(one.personId)?.name ?? 'Someone'} picks up ${String(one.jobs)} ${one.jobs === 1 ? 'job' : 'jobs'}, ${String(one.stars)} ★`}
                  </Text>
                ))}
              </Stack>
            )}
          </Stack>
        )}
      </QueryState>
    </Tile>
  );
}
