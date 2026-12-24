import { Collapse, Group, Stack, UnstyledButton } from '@mantine/core';
import { IconChevronDown, IconChevronRight } from '@tabler/icons-react';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import press from '../internal/press.module.css';
import { Icon } from './Icon';
import { Text } from './Text';

interface ExpanderProperties {
  /**
  What is folded away: "Calendars".
  */
  label: string;
  /**
  How many there are, shown beside the label.
  */
  count?: number;
  /**
  Open to begin with. Closed unless said.
  */
  isOpenAtFirst?: boolean;
  children: ReactNode;
}

/**
A heading that folds away what is under it: a list worth having to hand and
not worth the room until someone wants it. Closed, it is one line with how
many there are.
*/
export function Expander({ label, count, isOpenAtFirst = false, children }: ExpanderProperties) {
  const [isOpen, setIsOpen] = useState(isOpenAtFirst);
  return (
    <Stack gap="xs">
      <UnstyledButton
        aria-expanded={isOpen}
        className={pick(press, 'press')}
        onClick={() => {
          setIsOpen(!isOpen);
        }}
      >
        <Group gap="xs" wrap="nowrap">
          <Icon of={isOpen ? IconChevronDown : IconChevronRight} size="sm" />
          <Text kind="label">{label}</Text>
          {count === undefined ? null : <Text tone="quiet">{count}</Text>}
        </Group>
      </UnstyledButton>
      <Collapse expanded={isOpen}>{children}</Collapse>
    </Stack>
  );
}
