import { Group, SimpleGrid, Stack } from '@mantine/core';
import { Badge } from '../base/Badge';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { PersonDots } from '../people/PersonDots';

interface WeekLine {
  id: string;
  text: string;
  /**
  Colours of the people it is for; empty means everyone.
  */
  colors: readonly string[];
}

interface WeekDinner {
  title: string;
  /**
  A short note under the title: "30 minutes", "Start by 9 am".
  */
  tag?: string;
  /**
  The tag is something to do ahead of time, so it is drawn in coral.
  */
  isAhead?: boolean;
}

interface WeekDay {
  date: string;
  /**
  "Mon"
  */
  weekday: string;
  /**
  14
  */
  day: number;
  isToday?: boolean;
  lines: readonly WeekLine[];
  dinner?: WeekDinner;
}

interface WeekStripProperties {
  days: readonly WeekDay[];
}

/**
The week as seven columns: what is on each day, and dinner on the bottom line.
Today is the yellow one. A coral pill is the only extra: something that needs
doing ahead of that dinner.
*/
export function WeekStrip({ days }: WeekStripProperties) {
  return (
    <SimpleGrid cols={{ base: 2, sm: 4, lg: 7 }} spacing="sm">
      {days.map((day) => (
        <Panel key={day.date} kind={day.isToday ? 'accent' : 'lane'} radius="md" p="md">
          <Stack gap="md" h="100%" justify="space-between">
            <Stack gap="xs">
              <Group gap="xs" align="baseline" wrap="nowrap">
                <Title order={4}>{day.weekday}</Title>
                <Text tone="quiet">{day.day}</Text>
              </Group>
              {day.lines.map((line) => (
                <Group key={line.id} gap="xs" wrap="nowrap" align="center">
                  <PersonDots colors={line.colors} />
                  <Text size="sm">{line.text}</Text>
                </Group>
              ))}
            </Stack>
            <Stack gap="xs" align="flex-start">
              <Text size="xs" tone="quiet">
                Dinner
              </Text>
              <Title order={5}>{day.dinner?.title ?? 'Not planned yet'}</Title>
              {day.dinner?.tag && day.dinner.isAhead ? (
                <Badge size="sm" tone="attention">
                  {day.dinner.tag}
                </Badge>
              ) : null}
            </Stack>
          </Stack>
        </Panel>
      ))}
    </SimpleGrid>
  );
}
