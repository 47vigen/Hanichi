import {createFileRoute} from '@tanstack/react-router';

import {ChatShell} from './components/ChatShell';

export const Route = createFileRoute('/_protected/_page/chat')({
  component: ChatIndexPage
});

function ChatIndexPage() {
  return <ChatShell />;
}
