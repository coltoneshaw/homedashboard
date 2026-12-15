import { Tooltip } from '@mantine/core';
import { Badge } from '@/shared/ds';
import { useHealth } from './useHealth';

/**
The API's health and version, always visible in the header.
*/
export function HealthBadge() {
  const health = useHealth();

  if (health.isPending) {
    return <Badge tone="plain">API …</Badge>;
  }
  if (health.isError) {
    return (
      <Tooltip label={health.error.message}>
        <Badge tone="urgent">API down</Badge>
      </Tooltip>
    );
  }
  const isOk = health.data.status === 'ok';
  return (
    <Tooltip label={`version ${health.data.version}, database ${health.data.database}`}>
      <Badge tone={isOk ? 'good' : 'attention'}>{isOk ? 'API ok' : 'API degraded'}</Badge>
    </Tooltip>
  );
}
