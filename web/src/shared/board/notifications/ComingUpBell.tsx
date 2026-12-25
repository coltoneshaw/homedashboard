import { Indicator, Popover } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { IconBell } from '@tabler/icons-react';
import { useState } from 'react';
import type { Chime } from '@/shared/sounds';
import { IconButton, pick } from '@/shared/ds';
import { useDueChimes } from '../useDueChimes';
import { type FamilyPerson, useFamily } from '../useFamily';
import { type NotificationItem, NotificationPanel } from './NotificationPanel';
import classes from './ComingUpBell.module.css';

/**
How close a start is before its card turns coral.
*/
const SOON_MS = 5 * 60_000;

function startOf(chime: Chime) {
  return chime.timeLabel.split(' to ', 1)[0] ?? chime.timeLabel;
}

function personOf(chime: Chime, people: readonly FamilyPerson[]) {
  return chime.personIds
    .map((id) => people.find((person) => person.id === id))
    .find((person) => person !== undefined);
}

function whenOf(chime: Chime, now: number) {
  const minutes = Math.max(1, Math.ceil((chime.startsAt - now) / 60_000));
  return minutes === 1 ? 'In 1 min' : `In ${String(minutes)} min`;
}

/**
The bell in the header with the count of what is coming up, and the panel it opens: events whose
chime is due, soonest first. On a phone the panel is the width of the screen.
*/
export function ComingUpBell() {
  const { chimes, isAllowed, markGot, now } = useDueChimes();
  const { people } = useFamily();
  const isPhone = useMediaQuery('(max-width: 48em)');
  const [isOpen, setOpen] = useState(false);
  const count = chimes.length;
  const isSoon = chimes.some((chime) => chime.startsAt - now <= SOON_MS);
  const items: NotificationItem[] = chimes.map((chime) => {
    const person = personOf(chime, people);
    const start = startOf(chime);
    const detail = [person?.name, start, isAllowed ? undefined : 'No sound']
      .filter((part) => part !== undefined)
      .join(' · ');
    return {
      key: chime.key,
      title: chime.title,
      detail,
      action: chime.leaveLabel ? `Leave by ${chime.leaveLabel}` : undefined,
      when: whenOf(chime, now),
      isSoon: chime.startsAt - now <= SOON_MS,
      person,
      says: `${chime.title}, ${chime.timeLabel}${chime.leaveLabel ? `, leave by ${chime.leaveLabel}` : ''}`,
    };
  });
  return (
    <Popover
      opened={isOpen}
      onChange={setOpen}
      position={isPhone ? 'bottom' : 'bottom-end'}
      withArrow
      arrowSize={14}
      shadow="lg"
      radius="lg"
      middlewares={{ shift: { padding: 8 }, flip: false }}
    >
      <Popover.Target>
        <Indicator color="coral" label={count} disabled={count === 0}>
          <IconButton
            kind={isSoon ? 'primary' : 'soft'}
            size="md"
            label={count === 0 ? 'Coming up: nothing' : `Coming up: ${String(count)}`}
            icon={IconBell}
            isActive={count > 0}
            onClick={() => {
              setOpen((was) => !was);
            }}
          />
        </Indicator>
      </Popover.Target>
      <Popover.Dropdown className={pick(classes, 'panel')} p="md">
        <NotificationPanel
          title="Coming up"
          items={items}
          empty="Nothing coming up"
          noun={{ one: 'thing', many: 'things' }}
          onGotIt={(key) => {
            markGot(key);
            if (count === 1) setOpen(false);
          }}
        />
      </Popover.Dropdown>
    </Popover>
  );
}
