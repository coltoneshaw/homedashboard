/**
Sample content for the Admin sections that belong to no module: the screens
that are let in, the messages sent out, the theme and the outside services.
Each list is replaced by its own endpoints.
*/

/**
A screen that has been let in, and the token it holds.
*/
export interface DeviceRow {
  id: string;
  name: string;
  kind: string;
  lastSeen: string;
  isRevoked: boolean;
}

/**
A message sent out when something happens.
*/
export interface WebhookRow {
  id: string;
  name: string;
  event: string;
  url: string;
  isOn: boolean;
}

/**
Everything these sections keep while the app is open.
*/
export interface AdminState {
  devices: readonly DeviceRow[];
  webhooks: readonly WebhookRow[];
  activeTheme: string;
}

export const startingAdmin: AdminState = {
  devices: [
    { id: 'd-wall', name: 'Kitchen wall', kind: 'Wall', lastSeen: 'Just now', isRevoked: false },
    {
      id: 'd-laptop',
      name: 'Colton’s laptop',
      kind: 'Laptop',
      lastSeen: 'Today, 8:12 am',
      isRevoked: false,
    },
    {
      id: 'd-phone',
      name: 'Haley’s phone',
      kind: 'Phone',
      lastSeen: 'Yesterday',
      isRevoked: false,
    },
    { id: 'd-tablet', name: 'Old tablet', kind: 'Wall', lastSeen: 'October 3', isRevoked: true },
  ],
  webhooks: [
    {
      id: 'w-chore',
      name: 'Chore chime',
      event: 'A chore is done',
      url: 'https://n8n.home.example/webhook/chore-done',
      isOn: true,
    },
    {
      id: 'w-dinner',
      name: 'Dinner reminder',
      event: 'Dinner needs a head start',
      url: 'https://n8n.home.example/webhook/dinner-ahead',
      isOn: false,
    },
  ],
  activeTheme: 'everyday',
};

export const roles = ['Adult', 'Kid'] as const;
export const deviceKinds = ['Wall', 'Laptop', 'Phone'] as const;
export const webhookEvents = [
  'A chore is done',
  'A reward is bought',
  'Dinner needs a head start',
  'A goal is logged',
] as const;

/**
When each theme preset runs, by preset key.
*/
export const themeRuns: Readonly<Record<string, string>> = {
  everyday: 'All year',
  christmas: 'December 1 to January 1',
};

/**
Outside services the dashboard will read from. None is connected in this build.
*/
export const sampleIntegrations = [
  {
    name: 'Google Calendar',
    feeds: 'Everyone’s events on Today and Calendar.',
  },
  {
    name: 'Home Assistant',
    feeds: 'Lights, doors and temperature on House.',
  },
  {
    name: 'YNAB',
    feeds: 'How the month is going on Money, as percentages and words.',
  },
  {
    name: 'Strava',
    feeds: 'Runs and rides, logged to Physical goals.',
  },
  {
    name: 'Movie library',
    feeds: 'What is ready to watch and movie requests on Movies.',
  },
  {
    name: 'Recipes',
    feeds: 'Recipes, ingredients and steps on Meals.',
  },
] as const;
