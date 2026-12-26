import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { houseSpeaker } from '@/test/wireFixtures';
import { SpeakerRow } from './SpeakerRow';

const noop = () => undefined;

describe('SpeakerRow', () => {
  it.each([
    { isCompact: false, shows: true },
    { isCompact: true, shows: false },
  ])('compact $isCompact shows the artist, badge and volume: $shows', ({ isCompact, shows }) => {
    renderUi(
      <SpeakerRow
        speaker={houseSpeaker()}
        isBusy={false}
        onToggle={noop}
        onVolume={noop}
        isCompact={isCompact}
      />,
    );
    expect(screen.getByText('Living room')).toBeInTheDocument();
    expect(screen.getByText('Jingle Bell Rock')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Pause Living room' })).toBeInTheDocument();
    for (const present of [
      screen.queryByText('Bobby Helms'),
      screen.queryByText('Playing'),
      screen.queryByRole('slider', { name: 'Living room volume' }),
    ]) {
      if (shows) {
        expect(present).toBeInTheDocument();
      } else {
        expect(present).not.toBeInTheDocument();
      }
    }
  });
});
