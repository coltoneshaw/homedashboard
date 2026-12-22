import { Fragment } from 'react';
import { Box, Group, Stack } from '@mantine/core';
import { IconBackpack, IconSchool, IconSwimming } from '@tabler/icons-react';
import { Badge, Icon, PersonAvatar, samplePeople, Text, Tile, Title } from '@/shared/ds';

const [, haley, philip, winston] = samplePeople;
const kids = [
  { who: winston, leave: '8:05', soon: 'in 35 min' },
  { who: philip, leave: '8:05', soon: 'in 35 min' },
  { who: haley, leave: '8:20', soon: 'in 50 min' },
] as const;

const plan = [
  [IconSchool, '8:00', 'School run'],
  [IconSwimming, '15:30', 'Swimming'],
  [IconBackpack, 'Tonight', 'Pack the swim bags'],
] as const;

/**
When each child leaves for school, for the morning. Drawn from the sample
family until the school run has a source of its own.
*/
export function LeaveTimes() {
  return (
    <Tile label="Leave times" tone="sun">
      <Stack gap="sm">
        {kids.map(({ who, leave, soon }) => (
          <Group key={who.name} gap="sm" wrap="nowrap" justify="space-between">
            <Group gap="sm" wrap="nowrap">
              <PersonAvatar name={who.name} color={who.color} size="md" />
              <Text kind="strong" size="lg">
                {who.name}
              </Text>
            </Group>
            <Group gap="xs" wrap="nowrap">
              <Badge tone="plain">{soon}</Badge>
              <Title order={2}>{leave}</Title>
            </Group>
          </Group>
        ))}
      </Stack>
    </Tile>
  );
}

/**
What tomorrow holds, for the evening. Stands in for Leave times once the
morning is over.
*/
export function TomorrowsPlan() {
  return (
    <Tile label="Tomorrow's plan" tone="dark">
      <Box
        display="grid"
        style={{
          gridTemplateColumns: 'auto auto 1fr',
          columnGap: 'var(--mantine-spacing-sm)',
          rowGap: 'var(--mantine-spacing-sm)',
          alignItems: 'center',
        }}
      >
        {plan.map(([picture, time, what]) => (
          <Fragment key={what}>
            <Icon of={picture} size="md" />
            <Text kind="strong">{time}</Text>
            <Text>{what}</Text>
          </Fragment>
        ))}
      </Box>
    </Tile>
  );
}
