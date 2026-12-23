import { Breadcrumbs, Group, Stack, UnstyledButton } from '@mantine/core';
import { IconArrowLeft } from '@tabler/icons-react';
import type { ReactNode } from 'react';
import { IconButton } from '../base/IconButton';
import { Title } from '../base/Title';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { HeaderRow } from './HeaderRow';
import { useHeaderTools } from './headerTools';
import classes from './PageBar.module.css';

interface PageBarProperties {
  title: string;
  /**
  Shown as a back arrow when given.
  */
  onBack?: () => void;
  /**
  The pages above this one, outermost first: "Goals" over "Our year". Each
  is a way back to that page.
  */
  crumbs?: readonly { label: string; onOpen: () => void }[];
  /**
  Controls beside the title: a view switcher and the period it shows. On
  a phone they drop under the title, one to a line.
  */
  controls?: ReactNode;
  /**
  Buttons at the far end, the page's own (Add goal). One main action at
  most. They stay in the row.
  */
  actions?: ReactNode;
  /**
  Controls that fold into More with the screen's own when the row is
  narrow (Arrange).
  */
  tools?: ReactNode;
}

/**
The top of an inner screen: where you are, the way back, and what you can do here.
*/
export function PageBar({
  title,
  onBack,
  crumbs = [],
  controls,
  actions,
  tools,
}: PageBarProperties) {
  const shell = useHeaderTools();
  return (
    <HeaderRow
      room={onBack ? 12 : 9}
      lead={
        <Group
          gap="md"
          wrap="nowrap"
          miw={0}
          className={controls ? pick(classes, 'stacked') : undefined}
        >
          {onBack ? (
            <IconButton kind="quiet" size="lg" label="Back" onClick={onBack} icon={IconArrowLeft} />
          ) : null}
          <Stack gap={0} miw={0}>
            {crumbs.length > 0 ? (
              <Breadcrumbs component="nav" aria-label="You are in" separator="›">
                {crumbs.map((crumb) => (
                  <UnstyledButton key={crumb.label} onClick={crumb.onOpen}>
                    <Text size="sm" tone="quiet" truncate="end">
                      {crumb.label}
                    </Text>
                  </UnstyledButton>
                ))}
              </Breadcrumbs>
            ) : null}
            <Title order={2} phone="pageTitle" lineClamp={1}>
              {title}
            </Title>
          </Stack>
          {controls ? <div className={pick(classes, 'controls')}>{controls}</div> : null}
        </Group>
      }
      status={
        actions || shell.status ? (
          <>
            {shell.status}
            {actions}
          </>
        ) : undefined
      }
      tools={
        tools || shell.tools ? (
          <>
            {tools}
            {shell.tools}
          </>
        ) : undefined
      }
    />
  );
}
