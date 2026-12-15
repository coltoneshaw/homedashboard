import { Code } from '@mantine/core';
import { Badge } from '@/shared/ds';
import { CrudAdmin, rowActions } from '@/shared/admin';
import { webhookEvents } from './adminFixtures';
import type { WebhookRow } from './adminFixtures';
import { useAdmin } from './adminStore';

const blank: WebhookRow = { id: '', name: '', event: webhookEvents[0], url: '', isOn: true };

/**
Admin, Webhooks: messages sent to another service when something happens.
*/
export function WebhooksAdmin() {
  const [webhooks, setWebhooks] = useAdmin('webhooks');
  return (
    <CrudAdmin
      title="Webhooks"
      about="When something happens on the wall, the dashboard can tell another service."
      addLabel="Add a webhook"
      rows={webhooks}
      blank={blank}
      nameOf={(webhook) => webhook.name}
      columns={[
        { header: 'Name', cell: (webhook) => webhook.name },
        { header: 'When', cell: (webhook) => webhook.event },
        { header: 'Sends to', cell: (webhook) => <Code>{webhook.url}</Code> },
        {
          header: 'State',
          cell: (webhook) =>
            webhook.isOn ? <Badge tone="good">On</Badge> : <Badge tone="plain">Off</Badge>,
        },
      ]}
      fields={[
        { kind: 'text', key: 'name', label: 'Name', isRequired: true },
        { kind: 'select', key: 'event', label: 'When', options: webhookEvents },
        {
          kind: 'text',
          key: 'url',
          label: 'Sends to',
          isRequired: true,
          description: 'A web address that starts with https://',
          pattern: /^https:\/\/\S+$/,
          patternError: 'It has to start with https://',
        },
        { kind: 'switch', key: 'isOn', label: 'Turned on' },
      ]}
      {...rowActions(webhooks, setWebhooks)}
    />
  );
}
