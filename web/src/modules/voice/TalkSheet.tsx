import { useState } from 'react';
import { Stack } from '@mantine/core';
import type { VoiceConfirmed, VoiceProposal } from '@/lib/wire';
import type { SheetProperties } from '@/shared/board';
import { Button, Callout, Dialog, Form, Text } from '@/shared/ds';
import { useConfirm, useHear } from './useVoice';

interface Typed {
  text: string;
}

interface Kept {
  keep: readonly string[];
}

/**
What was typed, the things it made, and then what became of each. Nothing is added until the person presses
Add; each kept item is checked again by the server as its own screen would.
*/
function Talk({ onClose }: { onClose: () => void }) {
  const hear = useHear();
  const confirm = useConfirm();
  const [typed, setTyped] = useState<Typed>({ text: '' });
  const [proposal, setProposal] = useState<VoiceProposal | undefined>();
  const [kept, setKept] = useState<Kept>({ keep: [] });
  const [done, setDone] = useState<VoiceConfirmed | undefined>();

  if (done) {
    return (
      <Stack gap="md" w="100%">
        <Stack gap="xs" role="list">
          {done.results.map((result, index) => (
            <Text
              key={`${result.kind}-${String(index)}`}
              role="listitem"
              tone={result.isDone ? 'plain' : 'attention'}
            >
              {result.message}
            </Text>
          ))}
        </Stack>
        <Button onClick={onClose}>Close</Button>
      </Stack>
    );
  }

  if (proposal) {
    const heard = (
      <Text size="sm" tone="quiet">
        {typed.text}
      </Text>
    );
    const options = proposal.items.map((item, index) => ({
      value: String(index),
      label: item.summary,
    }));
    const number = kept.keep.length;
    return (
      <Stack gap="md" w="100%">
        {heard}
        {proposal.unclear.length > 0 ? (
          <Callout kind="info" title="Not understood">
            <Stack gap="xs">
              {proposal.unclear.map((part) => (
                <Text key={part} size="lg">
                  {part}
                </Text>
              ))}
              <Text size="sm" tone="quiet">
                Try: add milk to the groceries
              </Text>
            </Stack>
          </Callout>
        ) : null}
        {options.length === 0 ? (
          <Stack gap="md">
            <Text tone="quiet">Nothing to add.</Text>
            <Button
              kind="quiet"
              onClick={() => {
                setProposal(undefined);
              }}
            >
              Try again
            </Button>
          </Stack>
        ) : (
          <Form<Kept>
            fields={[{ kind: 'choices', key: 'keep', label: 'Add these', options }]}
            value={kept}
            onChange={setKept}
            submitLabel={number === 0 ? 'Add' : `Add ${String(number)}`}
            isBusy={confirm.isPending}
            {...(confirm.error && { error: confirm.error.message })}
            onSubmit={async (value) => {
              const items = value.keep.flatMap((each) => {
                const item = proposal.items[Number(each)];
                return item ? { kind: item.kind, fields: item.fields } : [];
              });
              if (items.length === 0) return;
              setDone(await confirm.mutateAsync(items));
            }}
            onCancel={onClose}
          />
        )}
      </Stack>
    );
  }

  return (
    <Stack gap="md" w="100%">
      <Form<Typed>
        fields={[
          {
            kind: 'textarea',
            key: 'text',
            label: 'What to add',
            description:
              'Groceries and to-dos: "add milk and eggs to the groceries, remind Wren to feed the dog".',
            isRequired: true,
          },
        ]}
        value={typed}
        onChange={setTyped}
        submitLabel="Show"
        isBusy={hear.isPending}
        {...(hear.error && { error: hear.error.message })}
        onSubmit={async (value) => {
          const made = await hear.mutateAsync(value.text);
          setKept({
            keep: made.items.flatMap((item, index) => (item.isSure ? String(index) : [])),
          });
          setProposal(made);
        }}
        onCancel={onClose}
      />
    </Stack>
  );
}

/**
Talk: type a sentence, see what it makes, and add what is right, in a dialog over the wall. What the sentence
asked for plainly is ticked; a guess (a bare list) is not, and one tap keeps it. The server decides again who
may add each one.
*/
export function TalkSheetView({ subject, onClose }: SheetProperties) {
  const isOpen = subject !== undefined;
  return (
    <Dialog opened={isOpen} onClose={onClose} title="Talk" centered size="xl">
      {isOpen ? <Talk onClose={onClose} /> : null}
    </Dialog>
  );
}
