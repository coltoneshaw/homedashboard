import { Tooltip, VisuallyHidden } from '@mantine/core';
import { IconVolume } from '@tabler/icons-react';
import type { MouseEvent } from 'react';
import { IconButton } from './IconButton';
import { isTooLong, useReading } from './readingContext';

interface ReadHereProperties {
  /**
  What is said when it is pressed: a short plain sentence from what the thing already shows.
  Nothing to say, no speaker.
  */
  says: string | undefined;
  /**
  What the thing is called: the button is "Read Feed the dogs".
  */
  name: string;
  /**
  Pulls the touch-size button back into a row it would make taller.
  */
  pull?: string;
}

/**
The small speaker beside a thing a kid can have read: no ring, quiet, the touch size to press.
Drawn only while reading mode is on and the thing has something to say, and it holds no room
otherwise. A press reads that one thing and is not a press on the row it sits in.
*/
export function ReadHere({ says, name, pull }: ReadHereProperties) {
  const reading = useReading();
  if (says === undefined || says === '' || isTooLong(says) || !reading.isOn) return null;
  const isNow = reading.current === says;
  const button = (
    <IconButton
      kind="soft"
      isTouchSized
      icon={IconVolume}
      label={`Read ${name}`}
      isActive={isNow}
      disabled={reading.isPaused === true}
      {...(pull && { my: pull })}
      onClick={(event: MouseEvent) => {
        // Not also a tick or a tap on the row the speaker sits in.
        event.stopPropagation();
        event.preventDefault();
        reading.read(says);
      }}
    />
  );
  const words = reading.failed?.says === says ? reading.failed.words : undefined;
  if (words === undefined) return button;
  // The server's own sentence at the speaker that failed: a quiet label that floats beside it (no
  // room taken, no dialog), and the same words in a status line for a screen reader.
  return (
    <>
      <Tooltip
        opened
        label={<span aria-hidden>{words}</span>}
        position="bottom-end"
        multiline
        maw="16rem"
      >
        {button}
      </Tooltip>
      <VisuallyHidden role="status">{words}</VisuallyHidden>
    </>
  );
}
