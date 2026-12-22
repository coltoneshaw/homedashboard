import { Group, Indicator, Popover, Stack, UnstyledButton, VisuallyHidden } from '@mantine/core';
import { IconMicrophone, IconUsers, IconVolume } from '@tabler/icons-react';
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
Where each person's page is on a screen, for Pages and My page, and whose
page is being shown.
*/
export interface DockFaces {
  href: (id: number) => string;
  /**
  What a link to someone's page is called: "Fi's goals".
  */
  label: (name: string) => string;
  /**
  Whose page this screen is showing, marked in Pages.
  */
  activeId?: number;
}

/**
Who is here on this screen, and what a tap on a face and Done do. The shell
fills it from the session; the dock only draws it.
*/
export interface DockHere {
  /**
  Who is signed in on this screen. Their face is ringed.
  */
  personId?: number;
  /**
  The kid a parent who is here is acting for: their face is ringed, the
  parent's keeps a small mark, and the dock reads "Alex for Finn".
  */
  actingForId?: number;
  /**
  A face was tapped: "this is me".
  */
  onFace: (id: number) => void;
  /**
  Done was tapped: being here ends.
  */
  onDone: () => void;
}

const meDefault: DockFaces = {
  href: (id) => `/me/${String(id)}`,
  label: (name) => `${name}'s day`,
};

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
  Where Pages and My page lead on this screen. Left out, each person's own
  dashboard. A screen that can show itself for one person (Goals) points
  them at that instead.
  */
  faces?: DockFaces;
  /**
  Who is here. Left out, nobody, and a face does nothing.
  */
  here?: DockHere;
}

/**
The bar along the bottom of every wall screen: where to go, the two voice
buttons and the faces. It sits low so the kids can reach it [DEV-11].

A face is a button that says "this is me" and never goes anywhere. Pages
lists everyone's page and changes nobody; My page and Done are there only
while someone is here.
*/
export function Dock({
  active,
  items,
  people,
  isReading,
  onToggleReading,
  onTalk,
  faces = meDefault,
  here,
}: DockProperties) {
  const nameOf = (id: number | undefined) => people.find((person) => person.id === id)?.name;
  const hereName = nameOf(here?.personId);
  const forName = nameOf(here?.actingForId);
  const forId = forName === undefined ? here?.personId : here?.actingForId;
  let words = 'Tap your face';
  if (hereName !== undefined)
    words = forName === undefined ? hereName : `${hereName} for ${forName}`;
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
          <Text size="sm" kind="strong" visibleFrom="xl">
            {words}
          </Text>
          {people.map((person) => {
            const isFor = person.id === forId;
            const isBehind = forName !== undefined && person.id === here?.personId;
            return (
              <UnstyledButton
                key={person.id}
                aria-label={person.name}
                aria-pressed={isFor}
                data-behind={isBehind || undefined}
                className={pick(classes, 'face')}
                onClick={() => {
                  here?.onFace(person.id);
                }}
              >
                <PersonAvatar
                  name={person.name}
                  color={person.color}
                  size="lg"
                  left={person.left}
                />
              </UnstyledButton>
            );
          })}
          <Popover position="top-end" shadow="md" withinPortal>
            <Popover.Target>
              <Button size="lg" kind="quiet" leftSection={<Icon of={IconUsers} />} visibleFrom="sm">
                Pages
              </Button>
            </Popover.Target>
            <Popover.Dropdown>
              <Stack gap="xs">
                {people.map((person) => (
                  <Button
                    key={person.id}
                    kind="bare"
                    size="md"
                    justify="start"
                    component={Link}
                    to={faces.href(person.id)}
                    aria-current={faces.activeId === person.id ? 'page' : undefined}
                  >
                    {faces.label(person.name)}
                  </Button>
                ))}
              </Stack>
            </Popover.Dropdown>
          </Popover>
          {forId === undefined || here === undefined ? null : (
            <>
              <Button
                size="lg"
                kind="soft"
                component={Link}
                to={faces.href(forId)}
                visibleFrom="sm"
              >
                My page
              </Button>
              <Button size="lg" kind="primary" onClick={here.onDone}>
                Done
              </Button>
            </>
          )}
        </Group>
      </Group>
    </Panel>
  );
}
