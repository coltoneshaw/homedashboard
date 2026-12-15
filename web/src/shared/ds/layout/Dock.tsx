import { Button, Group, Paper, Stack, Text, UnstyledButton } from '@mantine/core';
import {
  IconCalendar,
  IconCircleCheck,
  IconHome,
  IconLock,
  IconMicrophone,
  IconMovie,
  IconSun,
  IconTarget,
  IconToolsKitchen2,
  IconVolume,
} from '@tabler/icons-react';
import { Link } from 'react-router';
import { pick } from '../internal/pick';
import { PersonAvatar } from '../people/PersonAvatar';
import classes from './Dock.module.css';

const items = [
  { to: '/today', label: 'Today', icon: IconSun },
  { to: '/calendar', label: 'Calendar', icon: IconCalendar },
  { to: '/chores', label: 'Chores', icon: IconCircleCheck },
  { to: '/meals', label: 'Meals', icon: IconToolsKitchen2 },
  { to: '/goals', label: 'Goals', icon: IconTarget },
  { to: '/house', label: 'House', icon: IconHome },
  { to: '/movies', label: 'Movies', icon: IconMovie },
  { to: '/money', label: 'Money', icon: IconLock },
] as const;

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
  What a face is called for screen readers: "Philip's goals".
  */
  label: (name: string) => string;
  activeId?: number;
}

interface DockProperties {
  /**
  The path of the screen being shown, to mark its item.
  */
  active: string;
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
  people,
  isReading,
  onToggleReading,
  onTalk,
  faces,
}: DockProperties) {
  return (
    <Paper component="nav" aria-label="Screens" p="sm" shadow="md" radius="xl">
      <Group justify="space-between" gap="sm">
        <Group gap="xs" wrap="nowrap" className={pick(classes, 'items')} maw="100%">
          {items.map((item) => (
            <UnstyledButton
              key={item.to}
              component={Link}
              to={item.to}
              className={pick(classes, 'item')}
              aria-current={item.to === active ? 'page' : undefined}
            >
              <Stack gap={0} align="center">
                <item.icon className={pick(classes, 'icon')} aria-hidden />
                <Text size="sm" fw={700} inherit={false}>
                  {item.label}
                </Text>
              </Stack>
            </UnstyledButton>
          ))}
        </Group>
        <Group gap="sm" wrap="nowrap" visibleFrom="sm">
          <Button
            size="lg"
            color="sun"
            leftSection={<IconMicrophone aria-hidden />}
            onClick={onTalk}
          >
            Talk to me
          </Button>
          <Button
            size="lg"
            variant={isReading ? 'filled' : 'default'}
            leftSection={<IconVolume aria-hidden />}
            aria-pressed={isReading}
            onClick={onToggleReading}
          >
            Read to me
          </Button>
        </Group>
        <Group gap="sm" wrap="nowrap">
          <Text size="sm" fw={700} visibleFrom="lg">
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
    </Paper>
  );
}
