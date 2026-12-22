import { Group, Stack, useMantineTheme } from '@mantine/core';
import type { ReactNode } from 'react';
import { Badge } from '../base/Badge';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { useHeaderTools } from './headerTools';
import { Lights } from './Lights';

interface HeaderPill {
  id: string;
  label: string;
  icon?: ReactNode;
  /**
  Coral, for the one thing that needs attention today.
  */
  isUrgent?: boolean;
}

interface WallHeaderProperties {
  /**
  "10:05"
  */
  time: string;
  /**
  "am" or "pm", set small after the time.
  */
  period?: 'am' | 'pm';
  /**
  "Monday, December 14"
  */
  date: string;
  /**
  Weather and what is different about today. Two or three at most.
  */
  pills: readonly HeaderPill[];
  /**
  The far end: the light and dark switch, the company mode switch.
  */
  aside?: ReactNode;
}

/**
The top of every wall screen: the clock, the date, and a few pills for the
weather and what is different about today. A preset with a banner adds its
greeting and decoration here and nowhere else.
*/
export function WallHeader({ time, period, date, pills, aside }: WallHeaderProperties) {
  const preset = useMantineTheme().other.preset;
  const tools = useHeaderTools();
  return (
    <Stack gap="sm">
      {preset?.decoration === 'lights' ? <Lights /> : null}
      <Group justify="space-between" align="center" gap="lg">
        <Group gap="lg" align="center" wrap="nowrap" miw={0}>
          <Title order={1} phone="pageTitle" style={{ whiteSpace: 'nowrap', flexShrink: 0 }}>
            {time}
            {period ? ' ' : null}
            {period ? (
              <Text span size="md" tone="quiet" ml="xs" style={{ verticalAlign: 'baseline' }}>
                {period}
              </Text>
            ) : null}
          </Title>
          <Stack gap="xs" align="flex-start" miw={0}>
            <Title order={3} phone="itemName" lineClamp={1} maw="100%">
              {date}
            </Title>
            {preset?.banner ? (
              <Badge size="lg" color="banner">
                {preset.banner.greeting}
              </Badge>
            ) : null}
          </Stack>
        </Group>
        <Group gap="sm" align="center" miw={0}>
          {pills.map((pill) => (
            <Badge
              key={pill.id}
              size="lg"
              leftSection={pill.icon}
              {...(pill.isUrgent ? { color: 'coral' } : { variant: 'default' })}
            >
              <Text span inherit>
                {pill.label}
              </Text>
            </Badge>
          ))}
          {aside}
          {tools}
        </Group>
      </Group>
    </Stack>
  );
}
