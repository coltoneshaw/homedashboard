import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Badge } from './Badge';
import { Button } from './Button';
import { Callout } from './Callout';
import { Panel } from './Panel';
import { Text } from './Text';
import { Title } from './Title';

function drawn(text: string) {
  return screen.getByText(text).closest('[data-variant]');
}

describe('the bases', () => {
  it('draws each kind of button as a button a person can press', () => {
    renderUi(
      <>
        <Button>Sunday reset</Button>
        <Button kind="family">Add a goal</Button>
        <Button kind="quiet">Our year</Button>
        <Button kind="soft-danger">Revoke</Button>
      </>,
    );
    for (const name of ['Sunday reset', 'Add a goal', 'Our year', 'Revoke']) {
      expect(screen.getByRole('button', { name })).toBeEnabled();
    }
  });

  it('draws the quiet ones as outlines and leaves the rest filled', () => {
    renderUi(
      <>
        <Button>Main</Button>
        <Button kind="quiet">Other</Button>
        <Badge tone="plain">On track</Badge>
        <Badge tone="attention">Behind</Badge>
      </>,
    );
    expect(drawn('Main')).toBeNull();
    expect(drawn('Other')).toHaveAttribute('data-variant', 'default');
    expect(drawn('On track')).toHaveAttribute('data-variant', 'default');
    expect(drawn('Behind')).toBeNull();
  });

  it('announces an error as an alert and anything else as a status', () => {
    renderUi(
      <>
        <Callout kind="error" title="That did not save">
          That PIN is already taken.
        </Callout>
        <Callout kind="success" title="Saved" />
      </>,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('That PIN is already taken.');
    expect(screen.getByRole('status')).toHaveTextContent('Saved');
  });

  it('draws words, a heading and a box, and a box that is a link stays a link', () => {
    renderUi(
      <Panel kind="outlined" component="a" href="/admin/people">
        <Title order={3}>People</Title>
        <Text size="sm" tone="quiet">
          Names and PINs.
        </Text>
      </Panel>,
    );
    expect(screen.getByRole('link', { name: /People/ })).toHaveAttribute('href', '/admin/people');
    expect(screen.getByRole('heading', { level: 3, name: 'People' })).toBeVisible();
    expect(screen.getByText('Names and PINs.')).toBeVisible();
  });
});
