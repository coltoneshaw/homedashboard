import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fitGap, fitLayout, fitLine, fitRow } from '@/test/fitLayout';
import { renderModule } from '@/test/renderUi';
import { house, houseCamera, houseLight, houseScene, houseSpeaker } from '@/test/wireFixtures';
import { houseModule } from './module';

afterEach(() => {
  vi.restoreAllMocks();
});

/**
A house with more rooms, speakers, scenes and cameras than one row holds.
*/
const crowded = () =>
  house({
    lights: [
      ...house().lights,
      houseLight({ id: 'light.hall', name: 'Hall lamp', room: 'Hall', roomId: 'hall' }),
    ],
    speakers: [
      houseSpeaker(),
      houseSpeaker({ id: 'media_player.den', name: 'Den', track: 'Linus and Lucy' }),
      houseSpeaker({ id: 'media_player.boys', name: 'Boys room', track: 'Sleepy time' }),
    ],
    scenes: [
      houseScene(),
      houseScene({ id: 'scene.bedtime', name: 'Bedtime' }),
      houseScene({ id: 'scene.morning', name: 'Good morning' }),
    ],
    cameras: [
      houseCamera(),
      houseCamera({ id: 'camera.porch', name: 'Porch' }),
      houseCamera({ id: 'camera.yard', name: 'Back yard' }),
    ],
  });

describe('a House tile with more than fits', () => {
  it.each([
    { list: 'Rooms', more: 'Show all 3 rooms', sheet: 'Lights', last: 'Hall lamp' },
    { list: 'Speakers', more: 'Show all 3 speakers', sheet: 'Speakers', last: 'Sleepy time' },
    { list: 'Scenes', more: 'Show all 3 scenes', sheet: 'Scenes', last: 'Good morning' },
    { list: 'Cameras', more: 'Show all 3 cameras', sheet: 'Cameras', last: 'Back yard' },
    {
      list: 'Around the house',
      more: 'Show all 6 things',
      sheet: 'Around the house',
      last: 'Bins day',
    },
  ])(
    '$list keeps the whole rows that fit, and "+N more" opens them all',
    async ({ list, more, sheet, last }) => {
      fitLayout(fitRow + fitGap + fitLine);
      renderModule(houseModule, { at: '/house', api: { 'GET /house': crowded } });
      const button = await screen.findByRole('button', { name: more });
      expect(screen.getByRole('list', { name: list }).children).toHaveLength(1);
      expect(screen.queryByText(last)).not.toBeInTheDocument();
      await userEvent.click(button);
      const dialog = await screen.findByRole('dialog', { name: new RegExp(`^${sheet}`) });
      expect(within(dialog).getByText(last)).toBeVisible();
    },
  );
});
