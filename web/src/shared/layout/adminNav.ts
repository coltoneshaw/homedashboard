/**
Admin's navigation, in order. A fixed list: every admin page is here from the
start, so no feature ever appends to it.
*/
export interface AdminNavItem {
  label: string;
  to: string;
}

export const adminNav: AdminNavItem[] = [
  { label: 'People', to: '/admin/people' },
  { label: 'Devices and settings', to: '/admin/devices' },
  { label: 'Chores', to: '/admin/chores' },
  { label: 'Tasks', to: '/admin/tasks' },
  { label: 'Rewards', to: '/admin/rewards' },
  { label: 'Themes', to: '/admin/themes' },
  { label: 'Calendar', to: '/admin/calendar' },
  { label: 'Webhooks', to: '/admin/webhooks' },
  { label: 'Meals', to: '/admin/meals' },
  { label: 'Goals', to: '/admin/goals' },
  { label: 'Our year', to: '/admin/year' },
  { label: 'Integrations', to: '/admin/integrations' },
];
