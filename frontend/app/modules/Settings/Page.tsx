import {createFileRoute} from '@tanstack/react-router';

import {SettingsContent} from './modules/Models/Page';

export const Route = createFileRoute('/_protected/_page/settings')({
  component: SettingsPage
});

function SettingsPage() {
  return <SettingsContent defaultTab="appearance" />;
}
