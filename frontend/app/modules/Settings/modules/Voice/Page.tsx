import {createFileRoute} from '@tanstack/react-router';

import {SettingsContent} from '../Models/Page';

export const Route = createFileRoute('/_protected/_page/settings/voice')({
  component: VoiceSettingsPage
});

function VoiceSettingsPage() {
  return <SettingsContent defaultTab="voice" />;
}
