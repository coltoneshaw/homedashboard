import { Box, Group } from '@mantine/core';
import type { ReactNode } from 'react';
import { Panel, Steps, Text, TextLink, Title } from '@/shared/ds';

/**
Where the setup guide is read.
*/
const setupGuideUrl = 'https://github.com/coltoneshaw/homedashboard/blob/main/docs/onboarding.md';

/**
The five steps of setup, in order.
*/
const stepNames = ['Code', 'Household', 'You', 'Family', 'This screen'];

interface FlowFrameProperties {
  /**
  Which step shows, from 0. Left out on the screens that are not a step (Done, Finish setting up).
  */
  at?: number;
  /**
  The household's name, top right, once it is known.
  */
  householdName?: string | undefined;
  title: string;
  /**
  A word where the step bar goes ("Done"), for a screen that is not a step.
  */
  label?: string;
  /**
  Something above the title, and the title centered: the finished screen.
  */
  above?: ReactNode;
  /**
  A wide card, for a step with two columns.
  */
  isWide?: boolean;
  children: ReactNode;
}

/**
The page of a setup step: the step bar and the household's name above one
card, with room under it for the fixed bar of Back and Next.
*/
export function FlowFrame({
  at,
  householdName,
  title,
  label,
  above,
  isWide,
  children,
}: FlowFrameProperties) {
  return (
    <Box
      component="main"
      style={{ minHeight: '100vh', background: 'var(--mantine-color-body)' }}
      p="md"
    >
      <Box mx="auto" w="100%" maw={isWide ? '72em' : '40em'}>
        {/* The steps take the card's whole column so their names fit; the household's name sits above them. */}
        {at === undefined ? (
          <Group justify="space-between" align="flex-start" wrap="nowrap" gap="lg" mb="lg">
            <Box flex={1} miw={0}>
              {label ? <Text kind="strong">{label}</Text> : null}
            </Box>
            {householdName ? <Text kind="strong">{householdName}</Text> : null}
          </Group>
        ) : (
          <Box mb="lg">
            {householdName ? (
              <Group justify="flex-end" mb="xs">
                <Text kind="strong">{householdName}</Text>
              </Group>
            ) : null}
            <Steps labels={stepNames} at={at} />
          </Box>
        )}
        <Panel kind="surface" p="xl">
          {above ? (
            <Group justify="center" mb="md">
              {above}
            </Group>
          ) : null}
          <Title order={2} mb="lg" ta={above ? 'center' : undefined}>
            {title}
          </Title>
          {children}
        </Panel>
        {at === undefined ? null : (
          <Group justify="center" mt="md">
            <TextLink href={setupGuideUrl} target="_blank" rel="noreferrer" isStandalone>
              Setup guide
            </TextLink>
          </Group>
        )}
      </Box>
    </Box>
  );
}
