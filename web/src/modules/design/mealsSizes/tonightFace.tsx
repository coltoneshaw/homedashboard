import { Box, Group, SimpleGrid, Stack } from '@mantine/core';
import { Badge, Text } from '@/shared/ds';
import { nextStep, tomorrow, tonight, tonightNeeds, tonightSteps, toBuyFor } from './mealsSample';
import { Face, Head, Picture, Tick } from './parts';
import { css } from './css';
import { body, isPhone, note } from './shape';
import type { FaceProperties, Shape } from './shape';

const dinner = tonight;
const title = dinner?.title ?? '';
const missing = tonightNeeds.filter((item) => !item.isHave);
const missingNames = missing.map((item) => item.name.toLowerCase()).join(', ');

function CookLine({ shape }: { shape: Shape }) {
  return (
    <Group gap="xs" wrap="nowrap">
      <Face cook={dinner?.cook} />
      <Text size={body(shape)} kind="strong" className={css('cut')}>
        {`${dinner?.cook?.name ?? ''} cooks · ${dinner?.note ?? ''}`}
      </Text>
    </Group>
  );
}

function ToBuy({ shape, isNamed }: { shape: Shape; isNamed: boolean }) {
  if (missing.length === 0) return null;
  return isNamed ? (
    <Text size={note(shape)} tone="attention" kind="strong" className={css('cut')}>
      {`Still to buy: ${missingNames}`}
    </Text>
  ) : (
    <Badge tone="attention" size="lg">{`${missing.length} to buy`}</Badge>
  );
}

function NextStep({ shape }: { shape: Shape }) {
  return (
    <Text size={note(shape)} className={css('cut')}>
      <Text span size={note(shape)} kind="strong">{`Next, ${nextStep.time}: `}</Text>
      {nextStep.text}
    </Text>
  );
}

/**
1x1: the picture, the name, who cooks and when it is ready, and how many
things are still to buy.
*/
function Small({ shape }: { shape: Shape }) {
  return (
    <Stack gap="xs" className={css('fill')}>
      <Picture src={dinner?.photo} title={title} className={css('picture1x1')} />
      <Head shape={shape} lines={2}>
        {title}
      </Head>
      <CookLine shape={shape} />
      <ToBuy shape={shape} isNamed={false} />
    </Stack>
  );
}

/**
2x1 and the phone: adds the sides, the next step and what is still to buy
by name.
*/
function Wide({ shape }: { shape: Shape }) {
  return (
    <Group gap="lg" wrap="nowrap" align="stretch" className={css('fill')}>
      <Picture
        src={dinner?.photo}
        title={title}
        className={css(isPhone(shape) ? 'picturePhone' : 'picture2x1')}
      />
      <Stack gap="xs" flex={1} miw={0} justify="center">
        <Head shape={shape} lines={2}>
          {title}
        </Head>
        <Text size={body(shape)} className={css('cut')}>
          {`with ${dinner?.sides?.join(' and ') ?? ''}`}
        </Text>
        <CookLine shape={shape} />
        <NextStep shape={shape} />
        <ToBuy shape={shape} isNamed />
      </Stack>
    </Group>
  );
}

/**
2x2: the evening step by step with the times, everything it needs ticked
off against what is in the house, and tomorrow's dinner.
*/
function Large({ shape }: { shape: Shape }) {
  return (
    <Stack gap="md" className={css('fill')}>
      <Group gap="lg" wrap="nowrap" align="stretch">
        <Picture src={dinner?.photo} title={title} className={css('picture2x1', 'picture2x2')} />
        <Stack gap="xs" flex={1} miw={0} justify="center">
          <Head shape={shape} lines={2}>
            {title}
          </Head>
          <Text size={body(shape)} className={css('cut')}>
            {`with ${dinner?.sides?.join(' and ') ?? ''}`}
          </Text>
          <CookLine shape={shape} />
          <Text size={note(shape)}>Serves 6 · 30 minutes of work</Text>
        </Stack>
      </Group>
      <SimpleGrid cols={2} spacing="lg" className={css('rule')} pt="sm" flex={1}>
        <Stack gap={0} justify="space-between">
          <Text size="sm" kind="label">
            This evening
          </Text>
          {tonightSteps.map((step) => (
            <Group
              key={step.time}
              gap="sm"
              wrap="nowrap"
              py="xs"
              className={css('step')}
              mod={{ done: step.isDone, next: step === nextStep }}
            >
              <Text size="md" kind="strong" className={css('stepTime')}>
                {step.time}
              </Text>
              <Box className={css('stepDot')} mod={{ done: step.isDone }} />
              <Text size="md" className={css('two')}>
                {step.text}
              </Text>
            </Group>
          ))}
        </Stack>
        <Stack gap={0} justify="space-between">
          <Group justify="space-between">
            <Text size="sm" kind="label">
              It needs
            </Text>
            <Text size="sm" kind="strong" tone="attention">
              {`${missing.length} to buy`}
            </Text>
          </Group>
          {tonightNeeds.map((item) => (
            <Group key={item.name} gap="sm" wrap="nowrap" py="xs">
              <Tick isDone={item.isHave} />
              <Text
                size="md"
                className={css('cut')}
                flex={1}
                {...(item.isHave ? {} : { tone: 'attention', kind: 'strong' })}
              >
                {item.name}
              </Text>
              <Text size="sm" className={css('count')}>
                {item.amount}
              </Text>
            </Group>
          ))}
        </Stack>
      </SimpleGrid>
      <Group gap="sm" wrap="nowrap" className={css('rule')} pt="sm">
        <Text size="sm" kind="label">
          Tomorrow
        </Text>
        <Text size="md" kind="strong" className={css('cut')} flex={1}>
          {tomorrow?.title}
        </Text>
        <Face cook={tomorrow?.cook} />
        {tomorrow && toBuyFor(tomorrow.date) > 0 ? (
          <Text size="sm" kind="strong" tone="attention">
            {`${toBuyFor(tomorrow.date)} to buy`}
          </Text>
        ) : null}
      </Group>
    </Stack>
  );
}

export function TonightFace({ shape }: FaceProperties) {
  if (shape === '1x1') return <Small shape={shape} />;
  if (shape === '2x2') return <Large shape={shape} />;
  return <Wide shape={shape} />;
}
