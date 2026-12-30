import { useState } from 'react';
import type { SettingsProperties } from '@/shared/board';
import { Form } from '@/shared/ds';
import type { ListSettings } from './listSettings';
import { useLists } from './useLists';

interface Draft {
  listId: string;
}

/**
Which list the tile shows: every list this parent may see.
*/
export function ListSettingsPanel({
  settings,
  onChange,
  onDraft,
  onCancel,
}: SettingsProperties<ListSettings>) {
  const lists = useLists();
  const [draft, setDraft] = useState<Draft>({
    listId: settings.listId === 0 ? '' : String(settings.listId),
  });
  const options = (lists.data ?? []).map((list) => ({ value: String(list.id), label: list.name }));
  return (
    <Form<Draft>
      fields={[{ kind: 'select', key: 'listId', label: 'List', isRequired: true, options }]}
      value={draft}
      onChange={(next) => {
        setDraft(next);
        onDraft?.({ listId: Number(next.listId) || 0 });
      }}
      submitLabel="Save"
      onSubmit={(value) => {
        onChange({ listId: Number(value.listId) || 0 });
      }}
      {...(onCancel && { onCancel })}
    />
  );
}
