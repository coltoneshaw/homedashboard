import { Stack } from '@mantine/core';
import { IconArrowDown, IconArrowUp } from '@tabler/icons-react';
import { useRef } from 'react';
import { CrudAdmin, personChoices, PersonCell } from '@/shared/admin';
import { useFamily } from '@/shared/board';
import { Button, Callout, DataTable, IconButton, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { shortDay } from '@/lib/dates';
import type { ChoreJob, ChoreJobInput, ChoreTick } from '@/lib/wire';
import {
  useAddChoreJob,
  useChangeChoreJob,
  useOrderChoreJobs,
  useRemoveChoreJob,
  useUndoChoreTick,
} from './api/useChoreJobEdits';
import { useChoreJobs } from './api/useChoreJobs';
import { useChoreTicks } from './api/useChoreTicks';
import { useStarRules } from './api/useStarRules';

type Cadence = ChoreJobInput['cadence'];
type DayPart = ChoreJobInput['dayPart'];

/**
A job as the form holds it: every field is a string or a number, and an empty string is "not set".
*/
interface JobRow {
  id: string;
  title: string;
  note: string;
  cadence: string;
  /**
  Who does it; empty for up for grabs.
  */
  personId: string;
  stars: number;
  dayPart: string;
  /**
  Monday 1 to Sunday 7, for a weekly job; empty for none.
  */
  dueWeekday: string;
  dueOn: string;
}

const cadences: readonly { value: Cadence; label: string }[] = [
  { value: 'daily', label: 'Every day' },
  { value: 'weekly', label: 'Every week' },
  { value: 'monthly', label: 'Every month' },
  { value: 'once', label: 'Once' },
];
const dayParts: readonly { value: DayPart; label: string }[] = [
  { value: 'morning', label: 'Morning' },
  { value: 'anytime', label: 'Any time' },
  { value: 'evening', label: 'Evening' },
];
const weekdays = [
  { value: '', label: 'Any day' },
  { value: '1', label: 'Monday' },
  { value: '2', label: 'Tuesday' },
  { value: '3', label: 'Wednesday' },
  { value: '4', label: 'Thursday' },
  { value: '5', label: 'Friday' },
  { value: '6', label: 'Saturday' },
  { value: '7', label: 'Sunday' },
];

function labelOf(options: readonly { value: string; label: string }[], value: string) {
  return options.find((option) => option.value === value)?.label ?? value;
}

function rowOf(job: ChoreJob): JobRow {
  return {
    id: String(job.id),
    title: job.title,
    note: job.note ?? '',
    cadence: job.cadence,
    personId: job.personId === undefined ? '' : String(job.personId),
    stars: job.stars,
    dayPart: job.dayPart,
    dueWeekday: job.dueWeekday === undefined ? '' : String(job.dueWeekday),
    dueOn: job.dueOn ?? '',
  };
}

function inputOf(row: JobRow): ChoreJobInput {
  const note = row.note.trim();
  return {
    title: row.title.trim(),
    cadence: cadences.find((each) => each.value === row.cadence)?.value ?? 'weekly',
    stars: row.stars,
    dayPart: dayParts.find((each) => each.value === row.dayPart)?.value ?? 'anytime',
    ...(note !== '' && { note }),
    ...(row.personId !== '' && { personId: Number(row.personId) }),
    ...(row.cadence === 'weekly' &&
      row.dueWeekday !== '' && { dueWeekday: Number(row.dueWeekday) }),
    ...(row.cadence === 'once' && row.dueOn !== '' && { dueOn: row.dueOn }),
  };
}

/**
Admin, Chores: the job list as the server keeps it (add, change, order, remove), and the jobs that were done, each of which a parent can undo.
*/
export function ChoresAdmin() {
  const jobs = useChoreJobs();
  const ticks = useChoreTicks();
  const rules = useStarRules();
  const family = useFamily();
  const add = useAddChoreJob();
  const change = useChangeChoreJob();
  const remove = useRemoveChoreJob();
  const order = useOrderChoreJobs();
  const undo = useUndoChoreTick();
  // A second tap before the first is answered is not sent: pending state reaches the screen a beat late.
  const sending = useRef(false);
  const once = (send: (done: () => void) => void) => {
    if (sending.current) return;
    sending.current = true;
    send(() => {
      sending.current = false;
    });
  };

  const people = family.people.map((person) => ({
    id: String(person.id),
    name: person.name,
    color: person.color,
  }));
  const refusal = add.error ?? change.error ?? remove.error ?? order.error ?? undo.error;
  const isBusy = add.isPending || change.isPending || remove.isPending || order.isPending;

  const move = (list: readonly ChoreJob[], index: number, by: -1 | 1) => {
    const ids = list.map((job) => job.id);
    const [moved] = ids.splice(index, 1);
    if (moved === undefined) return;
    ids.splice(index + by, 0, moved);
    once((done) => {
      order.mutate(ids, { onSettled: done });
    });
  };

  return (
    <QueryState query={jobs} errorTitle="Could not load the jobs">
      {(list) => (
        <CrudAdmin
          title="Chores"
          about="Each job is done by one person, or is up for grabs, and earns stars each time."
          addLabel="Add job"
          isStacking
          rows={list.jobs.map((job) => rowOf(job))}
          blank={{
            id: '',
            title: '',
            note: '',
            cadence: 'weekly',
            personId: '',
            stars: rules.data?.starsPerWeeklyJob ?? 1,
            dayPart: 'anytime',
            dueWeekday: '',
            dueOn: '',
          }}
          nameOf={(row) => row.title}
          columns={[
            { header: 'Job', cell: (row) => row.title },
            {
              header: 'Who',
              cell: (row) => (
                <PersonCell
                  person={people.find((person) => person.id === row.personId)}
                  nobody="Up for grabs"
                />
              ),
            },
            { header: 'How often', cell: (row) => labelOf(cadences, row.cadence) },
            { header: 'When', cell: (row) => labelOf(dayParts, row.dayPart) },
            { header: 'Stars', cell: (row) => row.stars },
          ]}
          fields={[
            { kind: 'text', key: 'title', label: 'Job', isRequired: true },
            { kind: 'textarea', key: 'note', label: 'Note' },
            {
              kind: 'select',
              key: 'personId',
              label: 'Who',
              options: personChoices(people, 'Up for grabs'),
            },
            { kind: 'select', key: 'cadence', label: 'How often', options: cadences },
            { kind: 'select', key: 'dayPart', label: 'When', options: dayParts },
            {
              kind: 'select',
              key: 'dueWeekday',
              label: 'Due on',
              options: weekdays,
              isShown: (draft) => draft.cadence === 'weekly',
            },
            {
              kind: 'date',
              key: 'dueOn',
              label: 'Due on',
              isShown: (draft) => draft.cadence === 'once',
            },
            { kind: 'number', key: 'stars', label: 'Stars', min: 1, max: 10 },
          ]}
          rowActions={(row) => {
            const index = list.jobs.findIndex((job) => String(job.id) === row.id);
            return (
              <>
                <IconButton
                  kind="soft"
                  label={`Move ${row.title} up`}
                  icon={IconArrowUp}
                  disabled={index <= 0 || isBusy}
                  onClick={() => {
                    move(list.jobs, index, -1);
                  }}
                />
                <IconButton
                  kind="soft"
                  label={`Move ${row.title} down`}
                  icon={IconArrowDown}
                  disabled={index === -1 || index >= list.jobs.length - 1 || isBusy}
                  onClick={() => {
                    move(list.jobs, index, 1);
                  }}
                />
              </>
            );
          }}
          onAdd={(row) => {
            once((done) => {
              add.mutate(inputOf(row), { onSettled: done });
            });
          }}
          onSave={(row) => {
            once((done) => {
              change.mutate({ id: Number(row.id), job: inputOf(row) }, { onSettled: done });
            });
          }}
          onRemove={(id) => {
            once((done) => {
              remove.mutate(Number(id), { onSettled: done });
            });
          }}
        >
          {refusal ? (
            <Callout kind="error" title="That did not save">
              {refusal.message}
            </Callout>
          ) : null}
          <DoneList
            ticks={ticks}
            people={people}
            isUndoing={undo.isPending}
            onUndo={(tick) => {
              once((done) => {
                undo.mutate(tick.id, { onSettled: done });
              });
            }}
          />
        </CrudAdmin>
      )}
    </QueryState>
  );
}

function DoneList({
  ticks,
  people,
  isUndoing,
  onUndo,
}: {
  ticks: ReturnType<typeof useChoreTicks>;
  people: readonly { id: string; name: string; color: string }[];
  isUndoing: boolean;
  onUndo: (tick: ChoreTick) => void;
}) {
  return (
    <Stack gap="xs">
      <Title order={3}>Done</Title>
      <QueryState query={ticks} errorTitle="Could not load the done jobs">
        {(done) => (
          <DataTable
            columns={[
              { header: 'Job', cell: (tick: ChoreTick) => tick.title },
              {
                header: 'Who',
                cell: (tick) => (
                  <PersonCell
                    person={people.find((person) => person.id === String(tick.personId))}
                    nobody="Nobody"
                  />
                ),
              },
              { header: 'Day', cell: (tick) => shortDay(tick.tickedOn) },
              { header: 'Stars', cell: (tick) => tick.stars },
            ]}
            rows={done.ticks}
            rowKey={(tick) => tick.id}
            minWidth={520}
            isStacking
            isDense
            empty="Nothing done yet."
            actions={(tick) => (
              <Button
                kind="soft"
                aria-label={`Undo ${tick.title}`}
                disabled={isUndoing}
                onClick={() => {
                  onUndo(tick);
                }}
              >
                Undo
              </Button>
            )}
          />
        )}
      </QueryState>
    </Stack>
  );
}
