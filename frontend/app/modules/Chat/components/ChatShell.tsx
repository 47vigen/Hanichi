import {MessageCircle, SquarePen} from 'lucide-react';
import {useState} from 'react';
import {cn} from 'tailwind-variants';

import {useGetConversation} from '@API/Proxy/endpoints/chat/chat';

import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {HeaderBreadcrumb, PageHeader} from '@components/widget/AppBar';

import {ChatThread} from './ChatThread';
import {ConversationsList} from './ConversationsList';
import {NewChatDialog} from './NewChatDialog';

export type ChatShellProps = {
  conversationId?: string;
};

export const ChatShell = ({conversationId}: ChatShellProps) => {
  const [newChatOpen, setNewChatOpen] = useState(false);

  const activeConvQuery = useGetConversation(conversationId ?? '', {
    query: {enabled: Boolean(conversationId)}
  });
  const activeConv = activeConvQuery.data?.status === 200 ? activeConvQuery.data.data : undefined;

  return (
    <>
      <PageHeader
        back={conversationId ? {to: '/chat', label: 'پیام‌ها'} : undefined}
        title={
          conversationId ? (
            <HeaderBreadcrumb
              parent="پیام‌ها"
              parentLink={{to: '/chat'}}
              current={activeConv?.title ?? 'گفتگو'}
              isCurrentBidi={Boolean(activeConv)}
            />
          ) : (
            'پیام‌ها'
          )
        }
      />

      <Card className="grid h-full min-h-0 grid-rows-[minmax(0,1fr)] overflow-hidden rounded-none border-0 p-0 shadow-none lg:grid-cols-[22rem_minmax(0,1fr)] lg:rounded-card lg:border xl:grid-cols-[24rem_minmax(0,1fr)]">
        <ConversationsList
          activeConversationId={conversationId}
          onNewChat={() => setNewChatOpen(true)}
          className={cn(conversationId && 'hidden lg:flex')}
        />

        {conversationId ? (
          <ChatThread key={conversationId} conversationId={conversationId} />
        ) : (
          <div className="hidden flex-col items-center justify-center gap-3 bg-paper px-6 text-center lg:flex">
            <span className="grid size-14 place-items-center rounded-full bg-surface text-ink-soft ring-1 ring-line">
              <MessageCircle className="size-7" aria-hidden="true" />
            </span>
            <h2 className="text-base font-black text-ink">یک گفتگو را انتخاب کن</h2>
            <p className="max-w-xs text-sm text-ink-soft">
              فقط با هم‌گروهی‌هایت می‌توانی پیام بدهی. از فهرست سمت راست یک گفتگو باز کن یا گفتگوی جدیدی بساز.
            </p>
            <Button type="button" variant="primary" size="sm" onPress={() => setNewChatOpen(true)}>
              <SquarePen className="size-4" aria-hidden="true" />
              گفتگوی جدید
            </Button>
          </div>
        )}
      </Card>

      <NewChatDialog isOpen={newChatOpen} onOpenChange={setNewChatOpen} />
    </>
  );
};
