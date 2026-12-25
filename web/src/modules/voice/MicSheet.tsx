import { useEffect, useState } from 'react';
import { Box, Group, Stack } from '@mantine/core';
import { ApiError } from '@/lib/api';
import type { VoiceHeard } from '@/lib/wire';
import type { SheetProperties } from '@/shared/board';
import { useFamily } from '@/shared/board';
import { Badge, Button, Callout, Dialog, PersonAvatar, Text, TickRow } from '@/shared/ds';
import classes from './MicSheet.module.css';
import { listenOnce } from './listenOnce';
import { toWav } from './wav';
import { useListen } from './useListen';
import { useConfirm } from './useVoice';

function sentence(error: unknown): string {
  if (error instanceof ApiError) return error.message;
  if (error instanceof DOMException && error.name === 'NotAllowedError') {
    return 'The microphone is blocked.';
  }
  return 'Talk could not listen.';
}

/**
The dome: it swells with the voice while the microphone is open.
*/
function Dome({ level, isOn }: { level: number; isOn: boolean }) {
  const swell = isOn ? 1 + Math.min(level * 6, 0.5) : 1;
  return (
    <Box className={classes.dome} data-on={isOn} aria-hidden>
      <Box className={classes.swell} style={{ transform: `scale(${String(swell)})` }} />
    </Box>
  );
}

function Mic({ onClose }: { onClose: () => void }) {
  type Moment =
    | { name: 'listening' }
    | { name: 'working' }
    | { name: 'heard'; answer: VoiceHeard }
    | { name: 'failed'; message: string };
  const listen = useListen();
  const confirm = useConfirm();
  const family = useFamily();
  const [attempt, setAttempt] = useState(0);
  const [moment, setMoment] = useState<Moment>({ name: 'listening' });
  const [level, setLevel] = useState(0);
  const [kept, setKept] = useState<readonly boolean[]>([]);
  const [results, setResults] = useState<readonly { message: string; isDone: boolean }[]>();
  const { mutateAsync } = listen;

  useEffect(() => {
    const stopped = new AbortController();
    const isStopped = () => stopped.signal.aborted;
    let cancel = () => {
      // Nothing is open yet.
    };
    const run = async () => {
      try {
        const listening = await listenOnce((now) => {
          if (!isStopped()) setLevel(now);
        });
        cancel = listening.cancel;
        if (isStopped()) {
          listening.cancel();
          return;
        }
        const recording = await listening.recording;
        if (!recording || isStopped()) return;
        setMoment({ name: 'working' });
        const wav = await toWav(recording);
        const answer = await mutateAsync(new Blob([wav], { type: 'audio/wav' }));
        if (isStopped()) return;
        setKept(answer.items.map((item) => item.isSure));
        setMoment({ name: 'heard', answer });
      } catch (error: unknown) {
        if (!isStopped()) setMoment({ name: 'failed', message: sentence(error) });
      }
    };
    void run();
    return () => {
      stopped.abort();
      cancel();
    };
  }, [attempt, mutateAsync]);

  if (results) {
    return (
      <Stack gap="md" w="100%">
        <Stack gap="xs" role="list">
          {results.map((result, index) => (
            <Text
              key={`${result.message}-${String(index)}`}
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

  const again = () => {
    setMoment({ name: 'listening' });
    setLevel(0);
    setAttempt((last) => last + 1);
  };

  if (moment.name === 'failed') {
    return (
      <Stack gap="md" w="100%">
        <Callout kind="info" title="Not heard">
          {moment.message}
        </Callout>
        <Group gap="sm" wrap="nowrap">
          <Button onClick={again}>Try again</Button>
          <Button kind="quiet" onClick={onClose}>
            Close
          </Button>
        </Group>
      </Stack>
    );
  }

  if (moment.name === 'heard') {
    const { answer } = moment;
    const number = kept.filter(Boolean).length;
    return (
      <Stack gap="md" w="100%">
        <Text size="sm" tone="quiet" lineClamp={2}>
          {answer.heard}
        </Text>
        {answer.unclear.length > 0 ? (
          <Callout kind="info" title="Not understood">
            <Stack gap="xs">
              {answer.unclear.map((part) => (
                <Text key={part} size="lg">
                  {part}
                </Text>
              ))}
            </Stack>
          </Callout>
        ) : null}
        {answer.items.length === 0 ? (
          <Text tone="quiet">Nothing to add.</Text>
        ) : (
          <Stack gap="xs" role="list" w="100%">
            {answer.items.map((item, index) => {
              const guess = item.guessed?.[0];
              const person = guess
                ? family.people.find((each) => each.name === guess.name)
                : undefined;
              return (
                <TickRow
                  key={`${item.kind}-${item.summary}-${String(index)}`}
                  label={item.summary}
                  isChoice
                  isDone={kept[index] ?? false}
                  onChange={(isOn) => {
                    setKept((last) => last.map((was, at) => (at === index ? isOn : was)));
                  }}
                  aside={
                    guess ? (
                      <Group gap="xs" wrap="nowrap">
                        {person ? (
                          <PersonAvatar name={person.name} color={person.color} size="sm" />
                        ) : null}
                        <Badge tone="attention">{`${guess.name}?`}</Badge>
                      </Group>
                    ) : undefined
                  }
                />
              );
            })}
          </Stack>
        )}
        {confirm.error ? <Text tone="attention">{confirm.error.message}</Text> : null}
        <Group gap="sm" wrap="nowrap">
          {answer.items.length > 0 ? (
            <Button
              isBusy={confirm.isPending}
              isDisabled={number === 0}
              onClick={() => {
                const items = answer.items.flatMap((item, index) =>
                  kept[index] === true ? { kind: item.kind, fields: item.fields } : [],
                );
                if (items.length === 0) return;
                confirm.mutate(items, {
                  onSuccess: (done) => {
                    setResults(done.results);
                  },
                });
              }}
            >
              {number === 0 ? 'Add' : `Add ${String(number)}`}
            </Button>
          ) : null}
          <Button kind="quiet" onClick={again}>
            Try again
          </Button>
          <Button kind="quiet" onClick={onClose}>
            Close
          </Button>
        </Group>
      </Stack>
    );
  }

  const isListening = moment.name === 'listening';
  return (
    <Stack gap="md" w="100%" align="center">
      <Dome level={level} isOn={isListening} />
      <Text role="status" size="lg">
        {isListening ? 'Listening' : 'Working on it'}
      </Text>
      <Button kind="quiet" onClick={onClose}>
        Close
      </Button>
    </Stack>
  );
}

/**
Talk by voice: the microphone listens to one sentence and stops when the speaker does. What it heard comes
back as things to tick; nothing is added until a person presses Add. The recording lives in memory only and
is dropped when the answer comes or the sheet closes.
*/
export function MicSheetView({ subject, onClose }: SheetProperties) {
  const isOpen = subject !== undefined;
  return (
    <Dialog opened={isOpen} onClose={onClose} title="Talk" centered size="xl">
      {isOpen ? <Mic onClose={onClose} /> : null}
    </Dialog>
  );
}
