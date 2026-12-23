import { IconSettings } from '@tabler/icons-react';
import { Link } from 'react-router';
import { Button, Icon } from '@/shared/ds';
import { useSession } from './useSession';

/**
The way to Admin, in the header of every wall screen, for whoever the server
says may use it (`canAdmin`). Nobody else sees it. Where the header folds,
it is in More with the other controls.
*/
export function AdminButton() {
  const session = useSession();
  if (session.data?.canAdmin !== true) return null;
  return (
    <Button component={Link} to="/admin" kind="quiet" leftSection={<Icon of={IconSettings} />}>
      Admin
    </Button>
  );
}
