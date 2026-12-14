import {createFileRoute, redirect} from '@tanstack/react-router';

export const Route = createFileRoute('/_protected/_page/settings')({
  beforeLoad: () => {
    throw redirect({to: '/settings/models'});
  }
});
