import { Group, Stack, useMantineTheme } from '@mantine/core';
import type { ReactNode } from 'react';
import { Badge } from '../base/Badge';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { HeaderRow } from './HeaderRow';
import { useHeaderTools } from './headerTools';
import { Lights } from './Lights';
import classes from './WallHeader.module.css';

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
  "Mon, Dec 14": the date on a header too narrow for `date` beside the
  clock, where it goes on its own line under the clock. Left out, `date`.
  */
  shortDate?: string;
  /**
  Weather and what is different about today. Two or three at most.
  */
  pills: readonly HeaderPill[];
  /**
  The far end: the light and dark switch, the company mode switch.
  */
  aside?: ReactNode;
  /**
  What can be done here that stays in the row when the rest folds into More
  (Done while arranging).
  */
  actions?: ReactNode;
}

/**
The top of every wall screen: the clock, the date, and a few pills for the
weather and what is different about today. A preset with a banner adds its
greeting and decoration here and nowhere else.
*/
export function WallHeader({
  time,
  period,
  date,
  shortDate = date,
  pills,
  aside,
  actions,
}: WallHeaderProperties) {
  const preset = useMantineTheme().other.preset;
  const shell = useHeaderTools();
  const hasSays = pills.length > 0 || shell.says !== undefined;
  return (
    <Stack gap="xs">
      {preset?.decoration === 'lights' ? <Lights /> : null}
      <HeaderRow
        room={12}
        lead={
          <Group gap="md" align="center" wrap="nowrap" miw={0} className={pick(classes, 'when')}>
            <Title order={1} phone="pageTitle" style={{ whiteSpace: 'nowrap', flexShrink: 0 }}>
              {time}
              {period ? ' ' : null}
              {period ? (
                <Text
                  span
                  size="md"
                  tone="quiet"
                  ml="xs"
                  style={{ verticalAlign: 'baseline' }}
                  data-detail
                >
                  {period}
                </Text>
              ) : null}
            </Title>
            <Stack gap="xs" align="flex-start" miw={0}>
              <Title order={3} phone="itemName" maw="100%">
                <span className={pick(classes, 'long')}>{date}</span>
                <span className={pick(classes, 'short')}>{shortDate}</span>
              </Title>
              {preset?.banner ? (
                <Badge size="lg" color="banner" className={pick(classes, 'greeting')} data-detail>
                  {preset.banner.greeting}
                </Badge>
              ) : null}
            </Stack>
          </Group>
        }
        {...(hasSays && {
          says: (
            <Group gap="sm" wrap="nowrap">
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
              {shell.says}
            </Group>
          ),
        })}
        {...(shell.spare !== undefined && { spare: shell.spare })}
        {...(shell.status !== undefined && { status: shell.status })}
        actions={actions}
        tools={
          <>
            {aside}
            {shell.tools}
          </>
        }
      />
    </Stack>
  );
}
