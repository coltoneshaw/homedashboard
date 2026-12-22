import { Group, SimpleGrid, Stack } from '@mantine/core';
import { Badge } from '../base/Badge';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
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
          <Stack key={day.date} gap="xs" align="flex-start" miw={0} maw="100%">
            <Title order={4}>{day.weekday}</Title>
            {day.lines.map((line) => (
              <Group key={line.id} gap="xs" wrap="nowrap" miw={0} maw="100%">
                <PersonDots colors={line.colors} />
                <Text size="sm" truncate miw={0}>
                  {line.text}
                </Text>
              </Group>
            ))}
            <Text size="sm" tone="quiet">
              {day.dinner?.title ?? 'Dinner not planned'}
            </Text>
            {day.dinner?.tag && day.dinner.isAhead ? (
              <Badge size="sm" tone="attention">
                {day.dinner.tag}
              </Badge>
            ) : null}
          </Stack>
        ))}
      </SimpleGrid>
    </Tile>
  );
}
