import {useQueryClient} from '@tanstack/react-query';
import {useNavigate} from '@tanstack/react-router';
import {Loader2, MessageCircle, Search, Users} from 'lucide-react';
import {useMemo, useState} from 'react';

import {
  getListConversationsQueryKey,
  useListChatContacts,
  useOpenDirectConversation
} from '@API/Proxy/endpoints/chat/chat';
import type {TeamMemberRef} from '@API/Proxy/types';

import {BidiText} from '@components/ui/BidiText';
import {Dialog} from '@components/ui/Dialog';
import {UserAvatar} from '@components/ui/UserAvatar';

import {getChatErrorMessage} from '../utils';

export type NewChatDialogProps = {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
};

export const NewChatDialog = ({isOpen, onOpenChange}: NewChatDialogProps) => {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [search, setSearch] = useState('');
  const [openingUserId, setOpeningUserId] = useState<string | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const contactsQuery = useListChatContacts({
    query: {enabled: isOpen}
  });

  const openDirect = useOpenDirectConversation({
    mutation: {
      onSuccess: async (res) => {
        if (res.status === 200) {
          setErrorMessage(null);
          onOpenChange(false);
          await queryClient.invalidateQueries({queryKey: getListConversationsQueryKey()});
          await navigate({
            to: '/chat/$conversationId',
            params: {conversationId: res.data.id}
          });
        }
      },
      onError: (err) => {
        setErrorMessage(getChatErrorMessage(err, 'شروع گفتگو انجام نشد.'));
      },
      onSettled: () => {
        setOpeningUserId(null);
      }
    }
  });

  const contacts = useMemo(
    () => (contactsQuery.data?.status === 200 ? contactsQuery.data.data : []),
    [contactsQuery.data]
  );

  const filteredContacts = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return contacts;
    return contacts.filter(
      (c) => c.displayName.toLowerCase().includes(q) || (c.handle?.toLowerCase().includes(q) ?? false)
    );
  }, [contacts, search]);

  const handleSelectContact = (contact: TeamMemberRef) => {
    if (openingUserId) return;
    setErrorMessage(null);
    setOpeningUserId(contact.userId);
    openDirect.mutate({data: {userId: contact.userId}});
  };

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={(open) => {
        if (!open) {
          setSearch('');
          setErrorMessage(null);
        }
        onOpenChange(open);
      }}
      title="گفتگوی جدید"
      description="فقط با هم‌گروهی‌هایت می‌توانی پیام بدهی."
    >
      <div className="flex flex-col gap-3">
        <div className="relative">
          <Search
            className="pointer-events-none absolute start-3.5 top-1/2 size-4 -translate-y-1/2 text-ink-soft"
            aria-hidden="true"
          />
          <input
            type="search"
            dir="rtl"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="جستجوی نام یا نام کاربری…"
            className="h-10 w-full rounded-full border border-line bg-paper ps-10 pe-4 text-sm text-ink transition outline-none placeholder:text-ink-soft/70 focus:border-ink"
          />
        </div>

        {errorMessage && (
          <p
            role="alert"
            className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-xs font-semibold text-danger"
          >
            {errorMessage}
          </p>
        )}

        <div className="max-h-80 overflow-y-auto">
          {contactsQuery.isPending ? (
            <div className="flex flex-col gap-2 py-2">
              {[1, 2, 3].map((i) => (
                <div key={i} className="h-12 animate-pulse rounded-xl bg-line/40" />
              ))}
            </div>
          ) : contactsQuery.error ? (
            <p className="py-6 text-center text-sm text-ink-soft">
              {getChatErrorMessage(contactsQuery.error, 'دریافت فهرست مخاطبان انجام نشد.')}
            </p>
          ) : filteredContacts.length === 0 ? (
            <div className="flex flex-col items-center gap-2 py-8 text-center">
              <span className="grid size-10 place-items-center rounded-full bg-paper text-ink-soft">
                <Users className="size-5" aria-hidden="true" />
              </span>
              <p className="text-sm font-semibold text-ink">
                {contacts.length === 0 ? 'هم‌گروهی دیگری برای گفتگو نیست' : 'نتیجه‌ای پیدا نشد'}
              </p>
              <p className="max-w-xs text-xs text-ink-soft">فقط با هم‌گروهی‌هایت می‌توانی پیام بدهی.</p>
            </div>
          ) : (
            <ul className="flex flex-col gap-1">
              {filteredContacts.map((contact) => {
                const isOpening = openingUserId === contact.userId;
                return (
                  <li key={contact.userId}>
                    <button
                      type="button"
                      disabled={Boolean(openingUserId)}
                      onClick={() => handleSelectContact(contact)}
                      className="flex w-full cursor-pointer items-center justify-between gap-3 rounded-xl px-3 py-2.5 text-start transition outline-none hover:bg-ink/5 focus-visible:ring-2 focus-visible:ring-accent/40 disabled:opacity-60"
                    >
                      <div className="flex min-w-0 items-center gap-3">
                        <UserAvatar avatarKey={contact.avatarKey} name={contact.displayName} size="md" />
                        <div className="min-w-0">
                          <p className="truncate text-sm font-bold text-ink">
                            <BidiText>{contact.displayName}</BidiText>
                          </p>
                          {contact.handle && (
                            <p dir="ltr" className="truncate text-end text-xs text-ink-soft">
                              @{contact.handle}
                            </p>
                          )}
                        </div>
                      </div>

                      {isOpening ? (
                        <Loader2 className="size-4 shrink-0 animate-spin text-accent" aria-hidden="true" />
                      ) : (
                        <MessageCircle className="size-4 shrink-0 text-ink-soft" aria-hidden="true" />
                      )}
                    </button>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      </div>
    </Dialog>
  );
};
