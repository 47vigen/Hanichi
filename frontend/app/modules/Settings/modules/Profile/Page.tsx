import {createFileRoute} from '@tanstack/react-router';

import {SettingsContent} from '../Models/Page';

export const Route = createFileRoute('/_protected/_page/settings/profile')({
  component: ProfileSettingsPage
});

function ProfileSettingsPage() {
  return <SettingsContent defaultTab="profile" />;
}
