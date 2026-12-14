import { AdminPage } from '@/shared/ui/AdminPage';
import { ScreensCard } from './ScreensCard';
import { SettingsCard } from './SettingsCard';
import { TokensCard } from './TokensCard';

/**
Admin, Devices and settings: the enrolled screens with their enrol links, the
service tokens other systems use, and the household's settings.
*/
export function DevicesAdminPage() {
  return (
    <AdminPage title="Devices and settings">
      <ScreensCard />
      <TokensCard />
      <SettingsCard />
    </AdminPage>
  );
}
