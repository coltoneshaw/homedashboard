import { useState } from 'react';
import { useOpenSheet } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { searchSubject, SHELF_SHEET } from './sheets';

interface Draft {
  name: string;
}

const fields: FormField<Draft>[] = [
  { kind: 'text', key: 'name', label: 'Film name', isRequired: true },
];

/**
A film's name to look for, for the dock's Add: the results open in the
shelf, where a film is asked for.
*/
export function FilmFindSheet({ onClose }: SheetProperties) {
  const [draft, setDraft] = useState<Draft>({ name: '' });
  const { open } = useOpenSheet();
  return (
    <Dialog opened onClose={onClose} title="Find a movie">
      <Form
        fields={fields}
        value={draft}
        onChange={setDraft}
        submitLabel="Search"
        onCancel={onClose}
        onSubmit={(done) => {
          open(SHELF_SHEET, searchSubject(done.name.trim()));
        }}
      />
    </Dialog>
  );
}
