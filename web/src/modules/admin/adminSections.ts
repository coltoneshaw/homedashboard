/**
The twelve Admin sections, in the order the menu lists them.
*/
export const adminSections = [
  { path: 'people', label: 'People', about: 'Names, colours, who is a grown-up, and PINs.' },
  { path: 'chores', label: 'Chores', about: 'Jobs, who does them, how often, and their stars.' },
  { path: 'tasks', label: 'Tasks', about: 'One-off to-dos and who they belong to.' },
  { path: 'rewards', label: 'Rewards', about: 'What stars buy and what is on the spin wheel.' },
  { path: 'goals', label: 'Goals', about: 'Every goal on the wall, its pillar and its owner.' },
  { path: 'year', label: 'Our year', about: 'The year’s word, statement, question and pillars.' },
  { path: 'meals', label: 'Meals', about: 'Recipes, who cooks, and what is in the house.' },
  {
    path: 'calendar',
    label: 'Calendar',
    about: 'Which calendars feed the wall and what they show.',
  },
  { path: 'themes', label: 'Themes', about: 'The look of the wall, and which one is showing.' },
  {
    path: 'devices',
    label: 'Devices and tokens',
    about: 'Screens that are let in, and revoking one.',
  },
  { path: 'webhooks', label: 'Webhooks', about: 'Messages sent out when something happens.' },
  {
    path: 'integrations',
    label: 'Integrations',
    about: 'Outside services and what each will feed.',
  },
] as const;
