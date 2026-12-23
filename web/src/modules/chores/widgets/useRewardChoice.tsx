import { useState } from 'react';
import type { ReactNode } from 'react';
import type { RedemptionResult } from '@/lib/wire';
import { useFamily, useHere } from '@/shared/board';
import { ConfirmDialog, WhoDialog } from '@/shared/ds';
import { useBuyReward } from '../api/useBuyReward';
import { useSpin } from '../api/useSpin';
import { starsWords } from './shop';

/**
What is being chosen: a reward to buy, or a spin of the wheel.
*/
export type Choice =
  | { kind: 'buy'; rewardId: number; title: string; cost: number }
  | { kind: 'spin'; cost: number };

interface Asking {
  choice: Choice;
  step: 'who' | 'confirm';
  personId?: number;
}

/**
Spends the family's stars on a reward or a spin, asking first. Signed in, the
person here is who chose; at the bare wall it asks "Who is it?" with faces and
names that person without signing them in. Then it asks once, with the amount
in the words, and sends one write. A refusal stays in the question, in the
server's words. `onChosen` gets the server's answer.
*/
export function useRewardChoice(onChosen?: (result: RedemptionResult) => void): {
  choose: (choice: Choice) => void;
  dialogs: ReactNode;
} {
  const here = useHere();
  const family = useFamily();
  const buy = useBuyReward();
  const spin = useSpin();
  const [asking, setAsking] = useState<Asking>();
  // The server takes the signed-in person as who chose, whatever the body says.
  const signedIn = here.person;
  const named =
    signedIn?.name ?? family.people.find((person) => person.id === asking?.personId)?.name;

  const send = async () => {
    if (asking?.step !== 'confirm') return;
    const { choice, personId } = asking;
    const result =
      choice.kind === 'buy'
        ? await buy.mutateAsync({
            rewardId: choice.rewardId,
            ...(personId !== undefined && { personId }),
          })
        : await spin.mutateAsync(personId);
    onChosen?.(result);
  };

  const choice = asking?.choice;
  const title =
    choice === undefined
      ? ''
      : `Spend ${starsWords(choice.cost)} on ${choice.kind === 'buy' ? choice.title : 'a spin'}?`;
  const forWhom = named === undefined ? '' : `For ${named}.`;

  return {
    choose: (next) => {
      setAsking({ choice: next, step: signedIn ? 'confirm' : 'who' });
    },
    dialogs: (
      <>
        <WhoDialog
          opened={asking?.step === 'who'}
          title="Who is it?"
          people={family.people}
          onPick={(personId) => {
            setAsking((held) => held && { ...held, step: 'confirm', personId });
          }}
          onClose={() => {
            // The dialog closes itself after a pick: only a dismissal ends the choice.
            setAsking((held) => (held?.step === 'who' ? undefined : held));
          }}
        />
        <ConfirmDialog
          opened={asking?.step === 'confirm'}
          title={title}
          confirmLabel={choice?.kind === 'spin' ? 'Spin' : 'Get it'}
          cancelLabel="Cancel"
          kind="primary"
          onConfirm={send}
          onClose={() => {
            setAsking(undefined);
          }}
        >
          {forWhom}
        </ConfirmDialog>
      </>
    ),
  };
}
