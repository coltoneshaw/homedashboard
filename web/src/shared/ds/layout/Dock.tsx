import { Group, Indicator, Stack, UnstyledButton, VisuallyHidden } from '@mantine/core';
import { IconMicrophone, IconVolume } from '@tabler/icons-react';
import { useCallback, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router';
import { Icon } from '../base/Icon';
import type { IconPicture } from '../base/Icon';
import { Button } from '../base/Button';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { PersonAvatar } from '../people/PersonAvatar';
import classes from './Dock.module.css';

/**
One place the dock leads to: a module's screen.
*/
export interface DockItem {
  to: string;
  label: string;
  icon: IconPicture;
  /**
  How many things on that screen want a look. Drawn as a coral count on the icon.
  */
  count?: number;
}

interface DockPerson {
  id: number;
  name: string;
  color: string;
  left: number;
}

/**
Where the faces in the dock lead on a screen, and which one is chosen.
*/
export interface DockFaces {
  href: (id: number) => string;
  /**
  What a face is called for screen readers: "Fi's goals".
  */
  label: (name: string) => string;
  activeId?: number;
}

interface DockProperties {
  /**
  The path of the screen being shown, to mark its item.
  */
  active: string;
  /**
  The screens, in order. They come from the modules that are switched on.
  */
  items: readonly DockItem[];
  people: readonly DockPerson[];
  isReading: boolean;
  onToggleReading: () => void;
  onTalk: () => void;
  /**
  What tapping a face does on this screen. Left out, a face opens that
  person's own dashboard. A screen that can show itself for one person
  (Goals) points the faces at that instead.
  */
  faces?: DockFaces;
}

/**
The bar along the bottom of every wall screen: where to go, the two voice
buttons and the faces. It sits low so the kids can reach it [DEV-11].
*/
export function Dock({
  active,
  items,
  people,
  isReading,
  onToggleReading,
  onTalk,
  faces,
}: DockProperties) {
  const itemsReference = useRef<HTMLDivElement>(null);
  const [hasMore, setHasMore] = useState(false);
  const measure = useCallback(() => {
    const row = itemsReference.current;
    if (!row) return;
    setHasMore(row.scrollLeft + row.clientWidth < row.scrollWidth - 2);
  }, []);
  useEffect(() => {
    measure();
    window.addEventListener('resize', measure);
    return () => {
      window.removeEventListener('resize', measure);
    };
  }, [measure, items]);

  return (
    <Panel component="nav" aria-label="Screens" p="sm" shadow="md" radius="xl">
      <Group justify="space-between" gap="sm" wrap="nowrap" className={pick(classes, 'bar')}>
        <Group
          ref={itemsReference}
          gap="xs"
          wrap="nowrap"
          className={pick(classes, 'items')}
          data-more={hasMore ? 'true' : 'false'}
          onScroll={measure}
        >
          {items.map((item) => (
            <UnstyledButton
              key={item.to}
              component={Link}
              to={item.to}
              className={pick(classes, 'item')}
              aria-current={item.to === active ? 'page' : undefined}
            >
              <Indicator
                color="coral"
                size="lg"
                label={item.count ?? 0}
                disabled={(item.count ?? 0) <= 0}
              >
                <Stack gap={0} align="center">
                  <Icon of={item.icon} className={pick(classes, 'icon')} />
                  <Text size="sm" kind="strong" inherit={false} className={pick(classes, 'label')}>
                    {item.label}
                  </Text>
                </Stack>
              </Indicator>
              {(item.count ?? 0) > 0 ? (
                <VisuallyHidden>{`, ${String(item.count)} to look at`}</VisuallyHidden>
              ) : null}
            </UnstyledButton>
          ))}
        </Group>
        <Group gap="sm" wrap="nowrap" visibleFrom="sm">
          <Button
            size="lg"
            kind="family"
            leftSection={<Icon of={IconMicrophone} />}
            onClick={onTalk}
          >
            Talk to me
          </Button>
          <Button
            size="lg"
            kind={isReading ? 'primary' : 'quiet'}
            leftSection={<Icon of={IconVolume} />}
            aria-pressed={isReading}
            onClick={onToggleReading}
          >
            Read to me
          </Button>
        </Group>
        <Group gap="sm" wrap="nowrap" className={pick(classes, 'faces')}>
          <Text size="sm" kind="strong" visibleFrom="lg">
            Tap your face
          </Text>
          {people.map((person) => (
            <UnstyledButton
              key={person.id}
              component={Link}
              to={faces ? faces.href(person.id) : `/me/${person.id}`}
              aria-label={faces ? faces.label(person.name) : `${person.name}'s day`}
              aria-current={faces?.activeId === person.id ? 'true' : undefined}
              className={pick(classes, 'face')}
            >
              <PersonAvatar name={person.name} color={person.color} size="lg" left={person.left} />
            </UnstyledButton>
          ))}
        </Group>
      </Group>
    </Panel>
  );
}
