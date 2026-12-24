import { useConnectionsSaid } from '../useConnections';
import { useModulesSaid } from '../useModuleSwitches';

/**
The key of the speech integration and the id of the speech module: what the server names them.
*/
const SPEECH = 'speech';

/**
Read to me is there when the speech integration is connected and a parent has the speech module on:
both are what the server already says (integration states, the module list), so there is no flag of
its own. With either missing, or no server, it is not.
*/
export function useIsSpeechAvailable(): boolean {
  const connections = useConnectionsSaid();
  const said = useModulesSaid();
  const isConnected = connections?.some(
    (each) => each.key === SPEECH && each.state === 'connected',
  );
  const isOn = said?.modules.some((each) => each.id === SPEECH && each.isEnabled);
  return isConnected === true && isOn === true;
}
