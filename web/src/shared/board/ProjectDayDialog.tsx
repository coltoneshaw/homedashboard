import { useState } from 'react';
import type { Project } from '@/lib/wire';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { dayChangeOf, dayDraftOf, hasHours } from './projectDay';
import type { DayDraft } from './projectDay';
import { useChangeProject } from './useBoardTemplates';

const fieldsFor = (project: Project, draft: DayDraft): readonly FormField<DayDraft>[] => [
  {
    kind: 'date',
    key: 'day',
    label: project.dayLabel === 'Done by' ? 'Done by' : 'Day',
    placeholder: 'No day',
  },
  {
    kind: 'time',
    key: 'start',
    label: 'Starts',
    isPaired: true,
    isRequired: draft.end !== '',
    isShown: (d) => hasHours(project, d),
  },
  {
    kind: 'time',
    key: 'end',
    label: 'Ends',
    isRequired: draft.start !== '',
    isShown: (d) => hasHours(project, d),
  },
];

/**
A project's day and hours. Cleared, the project has no day; moved, its open
rows with a day move along with it.
*/
export function ProjectDayDialog({
  project,
  opened,
  onClose,
}: {
  project: Project;
  opened: boolean;
  onClose: () => void;
}) {
  const change = useChangeProject();
  const [draft, setDraft] = useState<DayDraft>(() => dayDraftOf(project));
  const [wasOpen, setWasOpen] = useState(opened);
  if (wasOpen !== opened) {
    setWasOpen(opened);
    setDraft(dayDraftOf(project));
    change.reset();
  }
  return (
    <Dialog opened={opened} onClose={onClose} title="Change day">
      <Form
        fields={fieldsFor(project, draft)}
        value={draft}
        onChange={setDraft}
        submitLabel="Save"
        onCancel={onClose}
        isBusy={change.isPending}
        error={change.error?.message}
        onSubmit={(done) => {
          const body = dayChangeOf(project, done);
          if (body === undefined) {
            onClose();
            return;
          }
          change.mutate({ id: project.id, change: body }, { onSuccess: onClose });
        }}
      />
    </Dialog>
  );
}
