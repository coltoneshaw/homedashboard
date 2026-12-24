import { useConnectionsSaid } from '../useConnections';

/**
The key the server gives the speech integration.
*/
const SPEECH = 'speech';

/**
Read to me is there when the speech integration is connected. The platform's own list of
connections says it, for any enrolled screen (the bare wall, a kid, a parent) and only for a module
that is on, so a module switched off is simply not in it. It is read again when an integration
changes. With no server, or the list not answered, it is not.
*/
export function useIsSpeechAvailable(): boolean {
  const connections = useConnectionsSaid();
  return connections?.some((each) => each.key === SPEECH && each.state === 'connected') === true;
}
