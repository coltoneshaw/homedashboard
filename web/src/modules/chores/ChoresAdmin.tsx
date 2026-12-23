import { Stack } from '@mantine/core';
import { IconArrowDown, IconArrowUp } from '@tabler/icons-react';
import { useRef } from 'react';
import { CrudAdmin, PersonCell } from '@/shared/admin';
import { useFamily } from '@/shared/board';
import { Button, Callout, DataTable, IconButton, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { shortDay } from '@/lib/dates';
import type { ChoreJob, ChoreTick } from '@/lib/wire';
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
import { blankJob, cadences, dayParts, inputOf, jobFields, labelOf, rowOf } from './parts/jobForm';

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
  const refusal = order.error ?? undo.error;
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
          blank={blankJob(rules.data?.starsPerWeeklyJob ?? 1)}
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
          fields={jobFields(people, 'Up for grabs')}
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
          onAdd={(row) => add.mutateAsync(inputOf(row))}
          onSave={(row) => change.mutateAsync({ id: Number(row.id), job: inputOf(row) })}
          onRemove={(id) => remove.mutateAsync(Number(id))}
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
// throwaway: web-only path check
