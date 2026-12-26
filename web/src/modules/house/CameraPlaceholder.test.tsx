import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { CameraPlaceholder } from './CameraFrame';

describe('CameraPlaceholder', () => {
  it.each([{ isShort: false }, { isShort: true }])(
    'short $isShort says the name and the failed picture',
    ({ isShort }) => {
      renderUi(
        <CameraPlaceholder
          name="Driveway"
          sentence="The camera did not answer."
          isShort={isShort}
        />,
      );
      expect(screen.getByText('Driveway')).toBeInTheDocument();
      expect(screen.getByRole('alert')).toHaveTextContent('The camera did not answer.');
    },
  );
});
