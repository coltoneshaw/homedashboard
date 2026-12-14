import { Badge, Tooltip } from '@mantine/core';
import { useHealth } from './useHealth';

/**
The API's health and version, always visible in the header.
*/
export function HealthBadge() {
  const health = useHealth();

  if (health.isPending) {
    return (
      <Badge color="gray" variant="light">
        API …
      </Badge>
    );
  }
  if (health.isError) {
    return (
      <Tooltip label={health.error.message}>
        <Badge color="red" variant="light">
          API down
        </Badge>
      </Tooltip>
    );
  }
  const isOk = health.data.status === 'ok';
  return (
    <Tooltip label={`version ${health.data.version}, database ${health.data.database}`}>
      <Badge color={isOk ? 'teal' : 'orange'} variant="light">
        {isOk ? 'API ok' : 'API degraded'}
      </Badge>
    </Tooltip>
  );
}
