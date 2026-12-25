import { useEffect, useState } from 'react';
import { Box, Group, Loader, Stack } from '@mantine/core';
import { IconCheck, IconMicrophone } from '@tabler/icons-react';
import { ApiError } from '@/lib/api';
import type { VoiceProposal } from '@/lib/wire';
import type { SheetProperties } from '@/shared/board';
import { useFamily } from '@/shared/board';
import { Badge, Button, Callout, Dialog, Icon, PersonAvatar, Text, TickRow } from '@/shared/ds';
import classes from './MicSheet.module.css';
import { listenOnce } from './listenOnce';
import { toWav } from './wav';
import { useListen } from './useListen';
import { useConfirm, useHear } from './useVoice';

function sentence(error: unknown): string {
  if (error instanceof ApiError) return error.message;
  if (error instanceof DOMException && error.name === 'NotAllowedError') {
    return 'The microphone is blocked.';
  }
  return 'Talk could not listen.';
}

// What the reader's refusals say on the screen, by problem type: the problem, then what to do.
const READER_WORDS: Record<string, { title: string; body: string }> = {
  voice_reader_down: { title: 'The reader is off', body: 'Try again later.' },
  voice_reader_slow: { title: 'That took too long', body: 'Try again.' },
  voice_reader_cut: { title: 'The reader stopped partway', body: 'Try again.' },
  voice_not_understood: {
    title: 'Nothing to add from that',
    body: 'Say it another way.',
  },
  voice_busy: { title: 'The reader is busy', body: 'Try again in a moment.' },
};

function readerWords(error: unknown): { title: string; body: string } {
  if (error instanceof ApiError && error.problemType) {
    const words = READER_WORDS[error.problemType];
    if (words) return words;
  }
  return { title: 'Not understood', body: sentence(error) };
}

const LONGEST_SECONDS = 15;

// Counts down while mounted; it mounts when listening starts.
function SecondsLeft() {
  const [elapsed, setElapsed] = useState(0);
  useEffect(() => {
    const tick = setInterval(() => {
      setElapsed((seconds) => seconds + 1);
    }, 1000);
    return () => {
      clearInterval(tick);
    };
  }, []);
  const left = Math.max(LONGEST_SECONDS - elapsed, 1);
  return <Text tone="quiet">{left === 1 ? '1 second left' : `${String(left)} seconds left`}</Text>;
}

/**
The dome: a microphone in a disc that swells with the voice, and a ring around it that closes over the
longest a sentence may take.
*/
function Dome({ level, isOn }: { level: number; isOn: boolean }) {
  const swell = isOn ? 1 + Math.min(level * 4, 0.06) : 1;
  return (
    <Box className={classes['dome']} data-on={isOn} aria-hidden>
      <svg className={classes['ring']} viewBox="0 0 100 100">
        <circle className={classes['track']} cx="50" cy="50" r="48" />
        {isOn ? (
          <circle className={classes['close']} cx="50" cy="50" r="48" pathLength="100" />
        ) : null}
      </svg>
      <Box className={classes['swell']} style={{ transform: `scale(${String(swell)})` }}>
        <Icon of={IconMicrophone} size="xl" />
      </Box>
    </Box>
  );
}

function Mic({ onClose }: { onClose: () => void }) {
  type Moment =
    | { name: 'listening' }
    | { name: 'working' }
    | { name: 'reading'; heard: string }
    | { name: 'heard'; heard: string; answer: VoiceProposal }
    | { name: 'failed'; title: string; message: string; heard?: string };
  const listen = useListen();
  const hear = useHear();
  const confirm = useConfirm();
  const family = useFamily();
  const [attempt, setAttempt] = useState(0);
  const [moment, setMoment] = useState<Moment>({ name: 'listening' });
  const [level, setLevel] = useState(0);
  const [kept, setKept] = useState<readonly boolean[]>([]);
  const [results, setResults] = useState<readonly { message: string; isDone: boolean }[]>();
  const { mutateAsync, reset } = listen;
  const { mutateAsync: hearAsync } = hear;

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
        let answer;
        try {
          answer = await mutateAsync(new Blob([wav], { type: 'audio/wav' }));
        } finally {
          // The recording is not kept as the write's variables once it has an answer or an error.
          reset();
        }
        if (isStopped()) return;
        // The words show at once; the reader places them in a second step. Listen's own items are ignored.
        const { heard } = answer;
        setMoment({ name: 'reading', heard });
        try {
          const placed = await hearAsync(heard);
          if (isStopped()) return;
          setKept(placed.items.map((item) => item.isSure));
          setMoment({ name: 'heard', heard, answer: placed });
        } catch (error: unknown) {
          const words = readerWords(error);
          if (!isStopped())
            setMoment({
              name: 'failed',
              title: words.title,
              message: words.body,
              heard,
            });
        }
      } catch (error: unknown) {
        if (!isStopped())
          setMoment({
            name: 'failed',
            title: 'Not heard',
            message: sentence(error),
          });
      }
    };
    void run();
    return () => {
      stopped.abort();
      cancel();
    };
  }, [attempt, mutateAsync, reset, hearAsync]);

  if (results) {
    return (
      <Stack gap="md" w="100%">
        <Group gap="sm" wrap="nowrap">
          <Icon of={IconCheck} size="xl" tone="active" />
          <Text size="xl" kind="strong">
            {`Added ${String(results.filter((result) => result.isDone).length)}`}
          </Text>
        </Group>
        <Stack gap="xs" role="list">
          {results.map((result, index) => (
            <Text
              size="lg"
              key={`${result.message}-${String(index)}`}
              role="listitem"
              tone={result.isDone ? 'plain' : 'attention'}
            >
              {result.message}
            </Text>
          ))}
        </Stack>
        <Button size="lg" onClick={onClose}>
          Close
        </Button>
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
        {moment.heard ? (
          <Text size="xl" kind="strong" lineClamp={3}>
            {`“${moment.heard}”`}
          </Text>
        ) : null}
        <Callout kind="info" title={moment.title}>
          {moment.message}
        </Callout>
        <Group gap="sm" wrap="wrap">
          <Button size="lg" onClick={again}>
            Try again
          </Button>
          <Button size="lg" kind="quiet" onClick={onClose}>
            Close
          </Button>
        </Group>
      </Stack>
    );
  }

  if (moment.name === 'reading') {
    return (
      <Stack gap="md" w="100%">
        <Text size="xl" kind="strong" lineClamp={3}>
          {`“${moment.heard}”`}
        </Text>
        <Group gap="sm" wrap="nowrap">
          <Loader size="sm" />
          <Text role="status" size="lg" tone="quiet">
            Working on it
          </Text>
        </Group>
        <Button size="lg" kind="quiet" onClick={onClose}>
          Close
        </Button>
      </Stack>
    );
  }

  if (moment.name === 'heard') {
    const { answer } = moment;
    const number = kept.filter(Boolean).length;
    return (
      <Stack gap="md" w="100%">
        <Text size="xl" kind="strong" lineClamp={3}>
          {`“${moment.heard}”`}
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
          <Text size="lg" tone="quiet">
            Nothing to add.
          </Text>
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
                  label={guess ? (item.fields['title'] ?? item.summary) : item.summary}
                  size="lg"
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
        {confirm.error ? (
          <Text size="lg" tone="attention">
            {confirm.error.message}
          </Text>
        ) : null}
        <Group gap="sm" wrap="wrap">
          {answer.items.length > 0 ? (
            <Button
              size="lg"
              loading={confirm.isPending}
              disabled={number === 0}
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
          <Button size="lg" kind="quiet" onClick={again}>
            Try again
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
      {isListening ? <SecondsLeft /> : null}
      <Button size="lg" kind="quiet" onClick={onClose}>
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
