import { useRef, useState } from 'react';
import { useFamily, useHere, useNow } from '@/shared/board';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import type { Repeat } from '@/lib/wire';
import { useAddTask } from '../api/useTasks';

interface AddTaskDialogProperties {
  opened: boolean;
  /**
  Who is picked when it opens: the person whose tile asked. Left out, whoever is signed in.
  */
  personId?: number | undefined;
  onClose: () => void;
}

interface Draft {
  title: string;
  who: readonly number[];
  repeat: Repeat | null;
}

/**
"Add a to-do": a title and faces to tap, more than one allowed. Whoever is
signed in is picked; a kid is offered only their own face; a parent anyone's.
One write per picked face through the ordinary route, so the server still
says who may (a refusal shows in the form in its words, and one a parent
could undo asks for a parent's PIN on its own). If one write fails, the
faces already done are unpicked, so Add again sends only what is left. The
bare wall has no one signed in: nobody is picked, and a write is the
server's to refuse or ask a PIN for.
*/
export function AddTaskDialog({ opened, personId, onClose }: AddTaskDialogProperties) {
  return (
    <Dialog opened={opened} onClose={onClose} title="Add a to-do" centered size="lg">
      {opened ? <AddTaskForm personId={personId} onClose={onClose} /> : null}
    </Dialog>
  );
}

function AddTaskForm({ personId, onClose }: { personId: number | undefined; onClose: () => void }) {
  const { people } = useFamily();
  const { person } = useHere();
  const add = useAddTask();
  const offered = person?.isKid ? people.filter((each) => each.id === person.id) : people;
  const first = personId ?? person?.id;
  // Until a face is tapped, the signed-in person (who may load late) is picked.
  const { today } = useNow();
  const [typed, setDraft] = useState<{
    title: string;
    who?: readonly number[];
    repeat: Repeat | null;
  }>({ title: '', repeat: null });
  const fallback = first !== undefined && offered.some((each) => each.id === first) ? [first] : [];
  const draft: Draft = { title: typed.title, who: typed.who ?? fallback, repeat: typed.repeat };
  const [error, setError] = useState<string>();
  // Set at once, so a held Enter sends once.
  const sending = useRef(false);
  const fields: readonly FormField<Draft>[] = [
    { kind: 'text', key: 'title', label: 'To-do', isRequired: true },
    { kind: 'people', key: 'who', label: 'For', people: offered, isRequired: true },
    // With no due day, a rule counts from today, as the server counts it.
    { kind: 'repeat', key: 'repeat', label: 'How often', start: () => today, isAnyDay: true },
  ];
  const send = async (done: Draft) => {
    if (sending.current) return;
    sending.current = true;
    setError(undefined);
    const left = [...done.who];
    try {
      for (const id of done.who) {
        await add.mutateAsync({
          title: done.title.trim(),
          personId: id,
          ...(done.repeat !== null && { repeat: done.repeat }),
        });
        left.shift();
      }
      onClose();
    } catch (error_) {
      setDraft({ ...done, who: left });
      setError(error_ instanceof Error ? error_.message : 'Could not add the to-do');
    } finally {
      sending.current = false;
    }
  };
  return (
    <Form
      fields={fields}
      value={draft}
      onChange={(next) => {
        setDraft(next);
      }}
      onSubmit={(done) => {
        void send(done);
      }}
      submitLabel="Add"
      onCancel={onClose}
      isBusy={add.isPending}
      error={error}
    />
  );
}
