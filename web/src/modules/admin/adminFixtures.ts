/**
Sample content for the Admin sections that belong to no module: the screens
that are let in, the messages sent out, the theme and the outside services.
Each list is replaced by its own endpoints.
*/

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
  webhooks: readonly WebhookRow[];
}

export const startingAdmin: AdminState = {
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
};

export const roles = ['Adult', 'Kid'] as const;
export const webhookEvents = [
  'A chore is done',
  'A reward is bought',
  'Dinner needs a head start',
  'A goal is logged',
] as const;
