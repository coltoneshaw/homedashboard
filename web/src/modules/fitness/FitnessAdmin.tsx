import { Stack } from '@mantine/core';
import { SectionHeader } from '@/shared/admin';
import { fitnessSettings } from './fitnessSettings';

/**
The unit weights are kept in, and the household's bar.
*/
export function FitnessAdmin() {
  return (
    <Stack gap="xs">
      <SectionHeader
        title="Fitness"
        about="Every weight is kept in this unit. Changing it converts nothing."
      />
      <fitnessSettings.SettingsForm />
    </Stack>
  );
}
