import { Group } from '@mantine/core';
import { useRef, useState } from 'react';
import { useFamily, useNow } from '@/shared/board';
import { Button, ConfirmDialog, Dialog, Form, Text } from '@/shared/ds';
import type { GoalDetail } from '@/lib/wire';
import { useChangeGoal } from '../api/useChangeGoal';
import { useDeleteGoal } from '../api/useDeleteGoal';
import { useGoalContainers } from '../api/useGoalContainers';
import { useCheckOffer } from '../api/useCheckOffer';
import { useGoalTypes } from '../api/useGoalTypes';
import { useOfferCheck } from '../api/useOfferCheck';
import { useOfferedChoices } from '../api/useOfferedChoices';
import { useMakeGoal } from '../api/useMakeGoal';
import { blankDraft, changeOf, draftOf, goalFields, newGoalOf } from './goalDraft';
import type { GoalDraft } from './goalDraft';
import { settle } from './newGoal';
import { isOffered, offeredFields, pickedOf, settlePicks, wholePick } from './offered';

interface GoalFormDialogProperties {
  isOpen: boolean;
  onClose: () => void;
  /**
  The goal to change; left out to add one.
  */
  goal?: GoalDetail;
  /**
  Who a new goal starts out as for: the person whose page it is.
  */
  owners?: readonly number[];
  /**
  Called after the goal is deleted, so the screen that showed it can leave.
  */
  onDeleted?: () => void;
}

/**
Adds a goal, or changes one. The server says who may: a refusal shows in the
form in its own words.
*/
export function GoalFormDialog(properties: GoalFormDialogProperties) {
  const { isOpen, onClose } = properties;
  return (
    <Dialog
      opened={isOpen}
      onClose={onClose}
      title={properties.goal ? 'Edit goal' : 'Add goal'}
      size="lg"
    >
      {isOpen ? <GoalFormBody {...properties} /> : null}
    </Dialog>
  );
}

function GoalFormBody({ goal, owners = [], onClose, onDeleted }: GoalFormDialogProperties) {
  const { people } = useFamily();
  const now = useNow();
  const types = useGoalTypes();
  const containers = useGoalContainers();
  const make = useMakeGoal();
  const change = useChangeGoal();
  const remove = useDeleteGoal();
  const check = useCheckOffer();
  const [unreadable, setUnreadable] = useState<string | undefined>(undefined);
  const [isAsking, setAsking] = useState(false);
  const typeList = types.data?.types ?? [];
  const containerList = containers.data?.containers ?? [];
  const [draft, setDraft] = useState<GoalDraft | undefined>(undefined);
  const shown = draft ?? (goal ? draftOf(goal) : blankDraft(typeList, containerList, owners));
  const type = typeList.find((each) => each.key === shown.kind);
  const choices = useOfferedChoices(
    goal || !isOffered(type) ? '' : type.key,
    goal || !isOffered(type) ? [] : (type.fields ?? []),
  );
  const suggested = useOfferCheck(
    goal || !isOffered(type) ? '' : type.key,
    goal || !isOffered(type) ? undefined : wholePick(shown, type),
  ).data?.suggestedTargetMilli;
  const fields = goalFields({
    ...(goal && { goal }),
    offered: offeredFields<GoalDraft>(goal ? undefined : type, choices),
    types: typeList,
    containers: containerList,
    people: people.map((person) => ({ id: person.id, name: person.name, color: person.color })),
  });
  const attempt = goal ? change : make;
  // A second tap before the first answer is back sends nothing.
  const sending = useRef(false);
  const done = {
    onSuccess: onClose,
    onSettled: () => {
      sending.current = false;
    },
  };
  return (
    <Form
      fields={fields}
      value={shown}
      onChange={(next) => {
        setUnreadable(undefined);
        setDraft(
          settlePicks(
            settle(next, typeList),
            typeList.find((each) => each.key === next.kind),
          ),
        );
      }}
      isBusy={attempt.isPending || check.isPending}
      error={(remove.error ?? attempt.error ?? check.error)?.message ?? unreadable}
      onCancel={onClose}
      submitLabel={goal ? 'Save' : 'Add goal'}
      // Delete is drawn only where the server says this reader manages the goal.
      // Not offering it at a bare wall is a choice about what a shared screen
      // shows (a permanent delete is not one prompt away), not a gate: the
      // server is the judge and would take a parent's PIN for it.
      footStart={
        goal?.can.canManage ? (
          <>
            <Button
              kind="soft-danger"
              disabled={remove.isPending}
              onClick={() => {
                setAsking(true);
              }}
            >
              Delete
            </Button>
            <ConfirmDialog
              opened={isAsking}
              onClose={() => {
                setAsking(false);
              }}
              title={`Delete ${goal.title}?`}
              confirmLabel="Delete"
              onConfirm={() => {
                if (remove.isPending) return;
                remove.mutate(goal.id, {
                  onSuccess: () => {
                    onDeleted?.();
                    onClose();
                  },
                });
              }}
            >
              This cannot be undone.
            </ConfirmDialog>
          </>
        ) : undefined
      }
      pinned={
        suggested !== undefined && shown.target === '' ? (
          <Group gap="sm" align="center">
            <Text size="sm" tone="quiet">
              Suggested target
            </Text>
            <Button
              kind="quiet"
              onClick={() => {
                setDraft({ ...shown, target: String(suggested / 1000) });
              }}
            >
              {`Use ${String(suggested / 1000)}`}
            </Button>
          </Group>
        ) : undefined
      }
      onSubmit={(value) => {
        if (sending.current) return;
        sending.current = true;
        if (goal) {
          change.mutate({ id: goal.id, change: changeOf(value, goal) }, done);
        } else if (isOffered(type)) {
          // The module that offered the type says first whether what was picked can be read.
          const picked = pickedOf(value, type) ?? {};
          check.mutate(
            { key: type.key, body: { picked } },
            {
              onSuccess: (answer) => {
                if (answer.state === 'missing') {
                  setUnreadable(answer.detail);
                  sending.current = false;
                  return;
                }
                make.mutate(newGoalOf(value, typeList, now.today), done);
              },
              onError: () => {
                sending.current = false;
              },
            },
          );
        } else {
          make.mutate(newGoalOf(value, typeList, now.today), done);
        }
      }}
    />
  );
}
