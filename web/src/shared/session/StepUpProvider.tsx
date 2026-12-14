import { Modal } from '@mantine/core';
import { type ReactNode, useState } from 'react';
import { ApiError } from '@/lib/api';
import type { Session } from '@/lib/wire';
import { usePeople } from '@/shared/people/usePeople';
import { QueryState } from '@/shared/ui/QueryState';
import { WallModal } from '@/shared/wall/WallModal';
import { cx } from '@/shared/wall/cx';
import { PinPad } from './PinPad';
import classes from './StepUpProvider.module.css';
import { type StepUp, StepUpContext, type StepUpResult, type StepUpTarget } from './stepUpContext';
import { useSession } from './useSession';
import { useStartPinSession } from './useStartPinSession';

function isAllowed(session: Session, target: StepUpTarget): boolean {
  return 'personId' in target ? session.personId === target.personId : session.canAdmin;
}

interface Pending {
  target: StepUpTarget;
  resolve: (result: StepUpResult) => void;
}

interface StepUpProviderProperties {
  /**
  `wall` hosts the PIN pad in the Blocks style; `admin` in plain Mantine.
  */
  variant: 'wall' | 'admin';
  children: ReactNode;
}

/**
Hosts the PIN pad for everything below it and provides `useStepUp`. One pad at
a time: asking again while it is open answers the earlier request with
`dismissed`.
*/
export function StepUpProvider({ variant, children }: StepUpProviderProperties) {
  const session = useSession();
  const [pending, setPending] = useState<Pending | null>(null);

  const stepUp: StepUp = (target) => {
    if (isAllowed(session, target)) return Promise.resolve<StepUpResult>('unlocked');
    pending?.resolve('dismissed');
    return new Promise<StepUpResult>((resolve) => {
      setPending({ target, resolve });
    });
  };
  const finish = (result: StepUpResult) => {
    pending?.resolve(result);
    setPending(null);
  };

  return (
    <StepUpContext value={stepUp}>
      {children}
      {pending !== null && (
        <StepUpDialog target={pending.target} variant={variant} onDone={finish} />
      )}
    </StepUpContext>
  );
}

interface StepUpDialogProperties {
  target: StepUpTarget;
  variant: 'wall' | 'admin';
  onDone: (result: StepUpResult) => void;
}

function StepUpDialog({ target, variant, onDone }: StepUpDialogProperties) {
  const session = useSession();
  const people = usePeople();
  const start = useStartPinSession();
  const [pickedId, setPickedId] = useState<number | null>(null);
  const isForPerson = 'personId' in target;
  const close = () => {
    onDone('dismissed');
  };

  // A PIN only ever works on an enrolled device. Someone signed in another way
  // either already has the rights or cannot get them here.
  const body =
    session.deviceId === undefined ? (
      <p className={cx(classes, 'note')}>This sign-in cannot unlock that here. Ask a parent.</p>
    ) : (
      <QueryState query={people} variant={variant} errorTitle="Could not load the family">
        {(everyone) => {
          const candidates = everyone.filter(
            (person) =>
              person.hasPin &&
              (isForPerson ? person.id === target.personId : person.role === 'parent'),
          );
          if (candidates.length === 0) {
            return (
              <p className={cx(classes, 'note')}>
                {isForPerson
                  ? 'There is no PIN for this yet. A parent can set one in Admin, under People.'
                  : 'No parent has a PIN yet. Set one on the server with "homedashboard pin reset".'}
              </p>
            );
          }
          const picked =
            candidates.find((person) => person.id === pickedId) ??
            (candidates.length === 1 ? candidates[0] : undefined);
          if (picked === undefined) {
            return (
              <div className={cx(classes, 'who')}>
                <p className={cx(classes, 'note')}>Who is unlocking?</p>
                <div className={cx(classes, 'choices')}>
                  {candidates.map((person) => (
                    <button
                      key={person.id}
                      type="button"
                      className={cx(classes, 'choice')}
                      onClick={() => {
                        setPickedId(person.id);
                      }}
                    >
                      {person.name}
                    </button>
                  ))}
                </div>
              </div>
            );
          }
          return (
            <PinPad
              title={`${picked.name}, enter your PIN`}
              error={start.error?.message}
              busy={start.isPending}
              locked={start.error instanceof ApiError && start.error.status === 429}
              onSubmit={(pin) => {
                start.mutate(
                  { personId: picked.id, pin },
                  {
                    onSuccess: () => {
                      onDone('unlocked');
                    },
                  },
                );
              }}
              onCancel={close}
            />
          );
        }}
      </QueryState>
    );

  const title = isForPerson ? 'Enter your PIN' : 'Parents only';
  if (variant === 'wall') {
    return (
      <WallModal opened onClose={close} title={title}>
        {body}
      </WallModal>
    );
  }
  return (
    <Modal opened onClose={close} title={title} centered>
      {body}
    </Modal>
  );
}
