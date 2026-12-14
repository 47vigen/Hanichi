import {createFileRoute, redirect} from '@tanstack/react-router';

export const Route = createFileRoute('/_protected/_page/settings/profile')({
  beforeLoad: () => {
    throw redirect({to: '/profile', replace: true});
  }
});
