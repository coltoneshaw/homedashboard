import { NavLink } from '@mantine/core';
import { useState } from 'react';
import { Link, useLocation } from 'react-router';
import { Text } from '@/shared/ds';
import type { AdminSection } from '@/shared/board';
import classes from './AdminPage.module.css';

type Group = AdminSection['group'];

/**
The folds of the Admin menu, in order. The platform names them; a section
picks one with its `group`.
*/
const groups: readonly { key: Group; label: string }[] = [
  { key: 'family', label: 'Family' },
  { key: 'everyday', label: 'Every day' },
  { key: 'goals', label: 'Goals' },
  { key: 'wall', label: 'Wall' },
  { key: 'system', label: 'System' },
];

/**
The order of the pages inside each fold, as the owner set it. A section not
named here comes last in its fold, in the order it came in.
*/
const order: readonly string[] = [
  // Family
  'household',
  'people',
  'visibility',
  // Every day
  'calendar',
  'sounds',
  'chores',
  'rewards',
  'meals',
  'tasks',
  // Goals
  'goals',
  'year',
  'fitness',
  'money',
  // Wall
  'themes',
  'screens',
  'devices',
  'plus',
  'modules',
  'things',
  'talk',
  // System
  'integrations',
  'seerr-users',
  'notices',
  'phones',
  'logs',
];

function placeOf(section: AdminSection): number {
  const at = order.indexOf(section.path);
  return at === -1 ? order.length : at;
}

/**
Admin home on top, then the five folds. The fold holding the open page opens
itself; a parent may open or close any other until the page changes.
*/
export function AdminMenu({
  sections,
  onGo,
}: {
  sections: readonly AdminSection[];
  onGo: () => void;
}) {
  const { pathname } = useLocation();
  const [chosen, setChosen] = useState<{ at: string; open: Partial<Record<Group, boolean>> }>({
    at: pathname,
    open: {},
  });
  const open = chosen.at === pathname ? chosen.open : {};
  return (
    <>
      <NavLink
        component={Link}
        to="/admin"
        label="Admin home"
        active={pathname === '/admin' || pathname === '/admin/'}
        className={classes['navLink']}
        onClick={onGo}
      />
      {groups.map((group) => {
        const inGroup = sections
          .filter((section) => section.group === group.key)
          .toSorted((a, b) => placeOf(a) - placeOf(b));
        if (inGroup.length === 0) return null;
        const hasOpenPage = inGroup.some((section) => pathname === `/admin/${section.path}`);
        return (
          <NavLink
            key={group.key}
            component="button"
            label={
              <Text kind="strong" span>
                {group.label}
              </Text>
            }
            opened={open[group.key] ?? hasOpenPage}
            onChange={(isOpen) => {
              setChosen({ at: pathname, open: { ...open, [group.key]: isOpen } });
            }}
            className={classes['navLink']}
            childrenOffset="md"
          >
            {inGroup.map((section) => (
              <NavLink
                key={section.path}
                component={Link}
                to={`/admin/${section.path}`}
                label={section.label}
                active={pathname === `/admin/${section.path}`}
                className={classes['navLink']}
                onClick={onGo}
              />
            ))}
          </NavLink>
        );
      })}
    </>
  );
}
