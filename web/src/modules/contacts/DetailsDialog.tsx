import { useState } from 'react';
import { Stack } from '@mantine/core';
import { Button, Dialog, Form, Text } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import type { PeopleDetails } from '@/lib/wire';
import { useSaveDetails } from './usePeople';

interface Draft {
  phone: string;
  email: string;
  address: string;
  notes: string;
}

const fields: readonly FormField<Draft>[] = [
  { kind: 'text', key: 'phone', label: 'Phone', maxLength: 40 },
  { kind: 'text', key: 'email', label: 'Email', maxLength: 200 },
  { kind: 'text', key: 'address', label: 'Address', maxLength: 300 },
  { kind: 'textarea', key: 'notes', label: 'Notes', maxLength: 2000 },
];

const LABELS: readonly { key: keyof Draft; label: string }[] = [
  { key: 'phone', label: 'Phone' },
  { key: 'email', label: 'Email' },
  { key: 'address', label: 'Address' },
  { key: 'notes', label: 'Notes' },
];

interface DetailsDialogProperties {
  id: number;
  name: string;
  details: PeopleDetails;
  onClose: () => void;
}

/**
A person's private part: phone, email, address and notes. The server sends it
only to a parent, so if it is here it is shown; Edit opens the same fields.
*/
export function DetailsDialog({ id, name, details, onClose }: DetailsDialogProperties) {
  const save = useSaveDetails();
  const [isEditing, setIsEditing] = useState(false);
  const [draft, setDraft] = useState<Draft>({
    phone: details.phone ?? '',
    email: details.email ?? '',
    address: details.address ?? '',
    notes: details.notes ?? '',
  });
  return (
    <Dialog opened onClose={onClose} title={`${name}, details`} centered size="lg">
      {isEditing ? (
        <Form
          fields={fields}
          value={draft}
          onChange={setDraft}
          submitLabel="Save"
          isBusy={save.isPending}
          error={save.error?.message}
          onCancel={() => {
            setIsEditing(false);
          }}
          onSubmit={() => {
            save.mutate(
              {
                id,
                body: {
                  phone: draft.phone.trim(),
                  email: draft.email.trim(),
                  address: draft.address.trim(),
                  notes: draft.notes.trim(),
                },
              },
              { onSuccess: onClose },
            );
          }}
        />
      ) : (
        <Stack gap="lg">
          {LABELS.map(({ key, label }) => (
            <Stack key={key} gap={0}>
              <Text size="md" tone="quiet">
                {label}
              </Text>
              <Text size="lg">{details[key] ?? 'Not set'}</Text>
            </Stack>
          ))}
          <Button
            onClick={() => {
              setIsEditing(true);
            }}
          >
            Edit details
          </Button>
        </Stack>
      )}
    </Dialog>
  );
}
