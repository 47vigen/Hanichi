import {createFileRoute} from '@tanstack/react-router';

import {ChatShell} from '../../components/ChatShell';

export const Route = createFileRoute('/_protected/_page/chat/$conversationId')({
  component: ChatThreadPage
});

function ChatThreadPage() {
  const {conversationId} = Route.useParams();
  return <ChatShell conversationId={conversationId} />;
}
