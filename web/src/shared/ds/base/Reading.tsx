import { Tooltip, VisuallyHidden } from '@mantine/core';
import { IconVolume } from '@tabler/icons-react';
import type { MouseEvent, ReactNode } from 'react';
import { pick } from '../internal/pick';
import { Icon } from './Icon';
import classes from './Reading.module.css';
import { isReadable, useReading } from './readingContext';

interface ReadWordsProperties {
  /**
  What is said when the words are pressed: a short plain sentence from what the thing already
  shows. Nothing to say, the words stay plain.
  */
  says: string | undefined;
  /**
  What the thing is called: the button is named "Read aloud: Feed the dogs".
  */
  name: string;
  children: ReactNode;
}

/**
The words of one thing a kid can have read: a chore's name, tonight's dinner, a dinner of the
week, an event's title. With Read off they are just the words. With it on they are a button
that reads that one thing, marked by one quiet line under them that takes no room; the thing
around them (a row, a tile) does not move and does not act when the words are pressed. A failed
press puts the server's own sentence beside the words and in a status line for a screen reader.
*/
export function ReadWords({ says, name, children }: ReadWordsProperties) {
  const reading = useReading();
  if (!isReadable(reading, says)) return children;
  const isNow = reading.current === says;
  const words = reading.failed?.says === says ? reading.failed.words : undefined;
  const button = (
    <button
      type="button"
      className={pick(classes, 'words')}
      aria-label={`Read aloud: ${name}`}
      aria-pressed={isNow}
      data-now={isNow || undefined}
      disabled={reading.isPaused === true}
      onClick={(event: MouseEvent) => {
        // Not also a tick, an open or a plan on whatever the words sit in.
        event.stopPropagation();
        event.preventDefault();
        reading.read(says);
      }}
    >
      {children}
      {reading.mark === 'glyph' ? <Icon of={IconVolume} size="sm" tone="quiet" /> : null}
    </button>
  );
  if (words === undefined) return button;
  return (
    <>
      <Tooltip
        opened
        label={<span aria-hidden>{words}</span>}
        position="bottom-start"
        multiline
        maw="16rem"
      >
        {button}
      </Tooltip>
      <VisuallyHidden role="status">{words}</VisuallyHidden>
    </>
  );
}
