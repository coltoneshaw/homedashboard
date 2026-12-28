import { Box, Breadcrumbs, Group, Stack, UnstyledButton } from '@mantine/core';
import { IconArrowLeft } from '@tabler/icons-react';
import { useEffect, useRef } from 'react';
import type { ReactNode } from 'react';
import { IconButton } from '../base/IconButton';
import { Title } from '../base/Title';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import press from '../internal/press.module.css';
import { HeaderRow } from './HeaderRow';
import { useHeaderTools } from './headerTools';
import classes from './PageBar.module.css';

interface PageBarProperties {
  title: string;
  /**
  What the page shows now, after the title ("December 14 to 20"). It goes
  first when the row is short: the title is never cut to keep it.
  */
  detail?: string;
  /**
  Whose page it is, before the title: a face. On a phone too narrow for the
  face and the title it goes, after the controls have folded.
  */
  face?: ReactNode;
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
  a phone they drop under the title and wrap; the way back stays beside it.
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
  /**
  The title takes focus when it is drawn, so a screen reader says where a
  link led: a page the reader did not choose (Page not found).
  */
  isTitleFocused?: boolean;
}

/**
The top of an inner screen: where you are, the way back, and what you can do here.
*/
export function PageBar({
  title,
  detail,
  face,
  onBack,
  crumbs = [],
  controls,
  actions,
  tools,
  isTitleFocused = false,
}: PageBarProperties) {
  const shell = useHeaderTools();
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    if (isTitleFocused) heading.current?.focus();
  }, [isTitleFocused]);
  const focus = isTitleFocused ? { ref: heading, tabIndex: -1 } : {};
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
          <div className={pick(classes, 'titled')}>
            {face ? (
              <Box data-detail="last" className={pick(classes, 'face')}>
                {face}
              </Box>
            ) : null}
            {onBack ? (
              // With a crumb above the title the way back is there too: on a short row the
              // arrow goes, after the controls have folded, and the title keeps its room.
              <Box
                className={pick(classes, 'face')}
                {...(crumbs.length > 0 ? { 'data-detail': 'last' } : {})}
              >
                <IconButton
                  kind="quiet"
                  size="lg"
                  label="Back"
                  onClick={onBack}
                  icon={IconArrowLeft}
                />
              </Box>
            ) : null}
            <Stack gap={0} miw={0}>
              {crumbs.length > 0 ? (
                <Breadcrumbs component="nav" aria-label="You are in" separator="›">
                  {crumbs.map((crumb) => (
                    <UnstyledButton
                      key={crumb.label}
                      className={`${pick(press, 'hit')} ${pick(classes, 'crumb')}`}
                      onClick={crumb.onOpen}
                    >
                      <Text size="sm" tone="quiet" truncate="end">
                        {crumb.label}
                      </Text>
                    </UnstyledButton>
                  ))}
                </Breadcrumbs>
              ) : null}
              {detail ? (
                <Title order={1} size="h2" phone="pageTitle" {...focus}>
                  <span className={pick(classes, 'named')}>
                    <span className={pick(classes, 'name')}>{title}</span>
                    <span className={pick(classes, 'detail')} data-detail>
                      {` · ${detail}`}
                    </span>
                  </span>
                </Title>
              ) : (
                <Title order={1} size="h2" phone="pageTitle" lineClamp={1} {...focus}>
                  {title}
                </Title>
              )}
            </Stack>
          </div>
          {controls ? <div className={pick(classes, 'controls')}>{controls}</div> : null}
        </Group>
      }
      says={shell.says}
      spare={shell.spare}
      status={shell.status}
      actions={actions}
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
