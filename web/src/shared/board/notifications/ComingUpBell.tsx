import { Popover } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { IconBell } from '@tabler/icons-react';
import { useState } from 'react';
import type { Chime } from '@/shared/sounds';
import { CountDot, IconButton, pick } from '@/shared/ds';
import { useDueChimes } from '../useDueChimes';
import { useRegistry } from '../registry';
import { useClearNotice, useNotices } from '../useNotices';
import { useOpenSheet } from '../useOpenSheet';
import { type FamilyPerson, useFamily } from '../useFamily';
import { type NotificationItem, NotificationPanel } from './NotificationPanel';
import classes from './ComingUpBell.module.css';

/**
How close a start is before its card turns coral.
*/
const SOON_MS = 5 * 60_000;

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
  const notices = useNotices();
  const { modules, noticeSheets, dismissibleNotices } = useRegistry();
  const clear = useClearNotice();
  const sheets = useOpenSheet();
  const count = chimes.length + notices.reduce((sum, notice) => sum + Math.max(1, notice.count), 0);
  const isSoon = chimes.some((chime) => chime.startsAt - now <= SOON_MS);
  const items: NotificationItem[] = chimes.map((chime) => {
    const person = personOf(chime, people);
    const start = chime.startLabel;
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
  const raised: NotificationItem[] = notices.map((notice) => {
    const sheet = noticeSheets.get(notice.type);
    return {
      key: `notice-${String(notice.id)}`,
      title: notice.title,
      detail: notice.detail,
      isSoon: notice.level === 'urgent',
      icon: modules.find((module) => module.id === notice.module)?.nav?.icon,
      count: notice.count > 1 ? notice.count : undefined,
      canGotIt: notice.kind === 'event' || dismissibleNotices.has(notice.type),
      gotItLabel: notice.kind === 'event' ? undefined : 'Dismiss',
      onOpen:
        sheet === undefined
          ? undefined
          : () => {
              setOpen(false);
              sheets.open(sheet, notice.subject);
            },
      says: `${notice.title}${notice.detail ? `, ${notice.detail}` : ''}`,
    };
  });
  const all = [...raised, ...items];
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
        <CountDot count={count}>
          <IconButton
            kind={isSoon ? 'primary' : 'soft'}
            size="md"
            label={count === 0 ? 'Notifications: nothing' : `Notifications: ${String(count)}`}
            icon={IconBell}
            isActive={count > 0}
            onClick={() => {
              setOpen((was) => !was);
            }}
          />
        </CountDot>
      </Popover.Target>
      <Popover.Dropdown className={pick(classes, 'panel')} p="md">
        <NotificationPanel
          title="Notifications"
          items={all}
          empty="Nothing new"
          noun={{ one: 'thing', many: 'things' }}
          total={count}
          onGotIt={(key) => {
            if (key.startsWith('notice-')) clear.mutate(Number(key.slice('notice-'.length)));
            else markGot(key);
            if (chimes.length + notices.length === 1) setOpen(false);
          }}
        />
      </Popover.Dropdown>
    </Popover>
  );
}
