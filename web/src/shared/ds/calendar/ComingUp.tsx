import { Badge, Group, SimpleGrid, Stack, Text, Title } from '@mantine/core';
import { Tile } from '../layout/Tile';
import { PersonDots } from '../people/PersonDots';

interface ComingDay {
  date: string;
  /**
  "Tue"
  */
  weekday: string;
  lines: readonly { id: string; text: string; colors: readonly string[] }[];
  dinner?: { title: string; tag?: string; isAhead?: boolean };
}

interface ComingUpProperties {
  /**
  The next few days, soonest first. Three fit beside the timeline on Today.
  */
  days: readonly ComingDay[];
}

/**
The next few days side by side, for Today: what is on, and dinner. The
whole week lives on Calendar. Coral is something to do ahead.
*/
export function ComingUp({ days }: ComingUpProperties) {
  return (
    <Tile label="Coming up" h="100%">
      <SimpleGrid cols={{ base: 1, sm: days.length }} spacing="md">
        {days.map((day) => (
          <Stack key={day.date} gap="xs" align="flex-start">
            <Title order={4}>{day.weekday}</Title>
            {day.lines.map((line) => (
              <Group key={line.id} gap="xs" wrap="nowrap">
                <PersonDots colors={line.colors} />
                <Text size="sm">{line.text}</Text>
              </Group>
            ))}
            <Text size="sm" c="dimmed">
              {day.dinner?.title ?? 'Dinner not planned'}
            </Text>
            {day.dinner?.tag && day.dinner.isAhead ? (
              <Badge size="sm" color="coral">
                {day.dinner.tag}
              </Badge>
            ) : null}
          </Stack>
        ))}
      </SimpleGrid>
    </Tile>
  );
}
