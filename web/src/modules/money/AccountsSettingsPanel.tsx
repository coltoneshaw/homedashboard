import { useState } from 'react';
import type { SettingsProperties } from '@/shared/board';
import { Form } from '@/shared/ds';
import type { AccountsSettings } from './accountsSettings';
import { useAccounts } from './useAccounts';

interface Draft {
  shown: string[];
}

/**
Which accounts the tile shows: one press per open account. None picked shows them all.
*/
export function AccountsSettingsPanel({
  settings,
  onChange,
  onDraft,
  onCancel,
}: SettingsProperties<AccountsSettings>) {
  const accounts = useAccounts();
  const [draft, setDraft] = useState<Draft>({ shown: [...settings.shown] });
  const options = (accounts.data?.accounts ?? []).map((account) => ({
    value: account.ref,
    label: account.name,
  }));
  return (
    <Form<Draft>
      fields={[
        {
          kind: 'choices',
          key: 'shown',
          label: 'Show',
          description: 'None picked: all accounts',
          options,
        },
      ]}
      value={draft}
      onChange={(next) => {
        setDraft(next);
        onDraft?.({ shown: next.shown });
      }}
      submitLabel="Save"
      onSubmit={(value) => {
        onChange({ shown: value.shown });
      }}
      {...(onCancel && { onCancel })}
    />
  );
}
