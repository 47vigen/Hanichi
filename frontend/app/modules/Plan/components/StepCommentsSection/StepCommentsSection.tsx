import {useQueryClient} from '@tanstack/react-query';
import {
  CheckCircle2,
  Circle,
  Globe,
  HelpCircle,
  Loader2,
  Lock,
  MessageSquare,
  Pencil,
  Reply,
  SendHorizontal,
  Trash2,
  X
} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getListStepCommentCountsQueryKey,
  getListStepCommentsQueryKey,
  useCreateStepComment,
  useDeleteStepComment,
  useListStepComments,
  useUpdateStepComment
} from '@API/Proxy/endpoints/comments/comments';
import type {CommentKind, CommentVisibility, StepComment} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {UserAvatar} from '@components/ui/UserAvatar';
import {ApiError} from '@libs/Http';
import {formatRelativeTimeFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {useIsGroupProject} from './useIsGroupProject';

const MAX_COMMENT_LENGTH = 2000;

const getCommentErrorMessage = (error: unknown, fallback: string): string => {
  if (error instanceof ApiError) {
    if (error.status === 403) return error.message || 'دسترسی لازم برای انجام این کار را ندارید.';
    if (error.status === 429) return error.message || 'تعداد درخواست‌ها زیاد است. کمی بعد دوباره تلاش کن.';
    if (error.status === 404) return error.message || 'دیدگاه مورد نظر پیدا نشد.';
    return error.message || fallback;
  }
  if (error instanceof Error) return error.message;
  return fallback;
};

export type StepCommentsSectionProps = {
  stepId: string;
  projectId: string;
  compact?: boolean;
};

type CommentItemProps = {
  comment: StepComment;
  isReply?: boolean;
  isBusy: boolean;
  onReply?: () => void;
  onToggleResolved: (comment: StepComment) => void;
  onSaveEdit: (commentId: string, text: string) => Promise<boolean>;
  onDelete: (commentId: string) => void;
};

const CommentItem = ({
  comment,
  isReply = false,
  isBusy,
  onReply,
  onToggleResolved,
  onSaveEdit,
  onDelete
}: CommentItemProps) => {
  const [isEditing, setIsEditing] = useState(false);
  const [editText, setEditText] = useState(comment.text);
  const [isSavingEdit, setIsSavingEdit] = useState(false);

  const isQuestion = comment.kind === 'question';
  const canToggleResolve = isQuestion && !isReply && (comment.mine || comment.canModerate);
  const canDelete = comment.mine || comment.canModerate;

  const handleSave = async () => {
    const trimmed = editText.trim();
    if (!trimmed || trimmed.length > MAX_COMMENT_LENGTH || isSavingEdit) return;
    setIsSavingEdit(true);
    const ok = await onSaveEdit(comment.id, trimmed);
    setIsSavingEdit(false);
    if (ok) {
      setIsEditing(false);
    }
  };

  return (
    <div
      className={cn(
        'flex items-start gap-2.5 rounded-2xl border border-line/80 bg-paper/70 p-3.5',
        isReply && 'bg-surface/80'
      )}
    >
      <UserAvatar
        avatarKey={comment.author.avatarKey}
        name={comment.author.displayName}
        size={isReply ? 'xs' : 'sm'}
      />

      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-1.5">
            <span className="text-xs font-bold text-ink">
              <BidiText>{comment.author.displayName}</BidiText>
            </span>

            {!isReply && (
              <Badge variant={isQuestion ? (comment.resolved ? 'success' : 'accent') : 'neutral'}>
                {isQuestion ? (
                  <>
                    {comment.resolved ? (
                      <CheckCircle2 className="size-3" aria-hidden="true" />
                    ) : (
                      <HelpCircle className="size-3" aria-hidden="true" />
                    )}
                    {comment.resolved ? 'پرسش · حل‌شده' : 'پرسش'}
                  </>
                ) : (
                  'نظر'
                )}
              </Badge>
            )}

            {comment.visibility === 'managers' && (
              <Badge variant="neutral">
                <Lock className="size-3" aria-hidden="true" />
                فقط مدیران
              </Badge>
            )}
          </div>

          <span className="text-[11px] font-medium text-ink-soft">
            {formatRelativeTimeFa(comment.createdAt)}
            {comment.editedAt && ' · ویرایش‌شده'}
          </span>
        </div>

        {isEditing ? (
          <div className="mt-2 flex flex-col gap-2">
            <textarea
              dir="rtl"
              rows={3}
              maxLength={MAX_COMMENT_LENGTH}
              value={editText}
              onChange={(e) => setEditText(e.target.value)}
              className="w-full resize-y rounded-xl border border-line bg-surface p-2.5 text-sm leading-relaxed text-ink outline-none focus:border-ink"
            />
            <div className="flex items-center justify-end gap-2">
              <Button
                type="button"
                variant="ghost"
                size="sm"
                isDisabled={isSavingEdit}
                onPress={() => {
                  setEditText(comment.text);
                  setIsEditing(false);
                }}
                className="h-8 px-3 text-xs"
              >
                انصراف
              </Button>
              <Button
                type="button"
                variant="primary"
                size="sm"
                isDisabled={!editText.trim() || isSavingEdit}
                onPress={() => void handleSave()}
                className="h-8 px-3 text-xs"
              >
                {isSavingEdit && <Loader2 className="size-3 animate-spin" aria-hidden="true" />}
                ذخیره
              </Button>
            </div>
          </div>
        ) : (
          <p className="mt-1.5 whitespace-pre-wrap break-words text-sm leading-relaxed text-ink">
            <BidiText>{comment.text}</BidiText>
          </p>
        )}

        {!isEditing && (
          <div className="mt-2 flex flex-wrap items-center gap-1">
            {canToggleResolve && (
              <button
                type="button"
                disabled={isBusy}
                onClick={() => onToggleResolved(comment)}
                className={cn(
                  'inline-flex h-7 cursor-pointer items-center gap-1 rounded-full px-2.5 text-[11px] font-bold transition outline-none focus-visible:ring-2 focus-visible:ring-accent/40 disabled:opacity-50',
                  comment.resolved
                    ? 'text-ink-soft hover:bg-ink/5 hover:text-ink'
                    : 'text-emerald-700 hover:bg-success-soft'
                )}
              >
                {comment.resolved ? (
                  <>
                    <Circle className="size-3" aria-hidden="true" />
                    بازگشایی پرسش
                  </>
                ) : (
                  <>
                    <CheckCircle2 className="size-3" aria-hidden="true" />
                    حل شد
                  </>
                )}
              </button>
            )}

            {!isReply && onReply && (
              <button
                type="button"
                onClick={onReply}
                className="inline-flex h-7 cursor-pointer items-center gap-1 rounded-full px-2.5 text-[11px] font-bold text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40"
              >
                <Reply className="size-3" aria-hidden="true" />
                پاسخ
              </button>
            )}

            {comment.mine && (
              <button
                type="button"
                disabled={isBusy}
                onClick={() => {
                  setEditText(comment.text);
                  setIsEditing(true);
                }}
                className="inline-flex h-7 cursor-pointer items-center gap-1 rounded-full px-2.5 text-[11px] font-bold text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40 disabled:opacity-50"
              >
                <Pencil className="size-3" aria-hidden="true" />
                ویرایش
              </button>
            )}

            {canDelete && (
              <button
                type="button"
                disabled={isBusy}
                onClick={() => onDelete(comment.id)}
                className="inline-flex h-7 cursor-pointer items-center gap-1 rounded-full px-2.5 text-[11px] font-bold text-danger/80 transition outline-none hover:bg-danger-soft hover:text-danger focus-visible:ring-2 focus-visible:ring-accent/40 disabled:opacity-50"
              >
                <Trash2 className="size-3" aria-hidden="true" />
                حذف
              </button>
            )}
          </div>
        )}
      </div>
    </div>
  );
};

export const StepCommentsSection = ({stepId, projectId, compact = false}: StepCommentsSectionProps) => {
  const queryClient = useQueryClient();
  const isGroupProject = useIsGroupProject(projectId);
  const commentsQuery = useListStepComments(stepId);

  const [text, setText] = useState('');
  const [kind, setKind] = useState<CommentKind>('comment');
  const [visibility, setVisibility] = useState<CommentVisibility>('everyone');
  const [replyingToId, setReplyingToId] = useState<string | null>(null);
  const [replyText, setReplyText] = useState('');
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const invalidateComments = async () => {
    await Promise.all([
      queryClient.invalidateQueries({queryKey: getListStepCommentsQueryKey(stepId)}),
      queryClient.invalidateQueries({queryKey: getListStepCommentCountsQueryKey(projectId)})
    ]);
  };

  const createComment = useCreateStepComment();
  const updateComment = useUpdateStepComment();
  const deleteComment = useDeleteStepComment();

  const comments = useMemo(
    () => (commentsQuery.data?.status === 200 ? commentsQuery.data.data : []),
    [commentsQuery.data]
  );

  // Organize into 1-level threads
  const {topLevel, repliesByParent} = useMemo(() => {
    const byId = new Set(comments.map((c) => c.id));
    const roots: StepComment[] = [];
    const replies = new Map<string, StepComment[]>();

    for (const c of comments) {
      if (c.parentId && byId.has(c.parentId)) {
        const list = replies.get(c.parentId) ?? [];
        list.push(c);
        replies.set(c.parentId, list);
      } else {
        roots.push(c);
      }
    }

    return {topLevel: roots, repliesByParent: replies};
  }, [comments]);

  const handleCreateTopLevel = async () => {
    const trimmed = text.trim();
    if (!trimmed || trimmed.length > MAX_COMMENT_LENGTH || createComment.isPending) return;
    setErrorMessage(null);
    try {
      await createComment.mutateAsync({
        stepId,
        data: {
          text: trimmed,
          kind,
          visibility: isGroupProject ? visibility : undefined
        }
      });
      setText('');
      await invalidateComments();
    } catch (err) {
      setErrorMessage(getCommentErrorMessage(err, 'ثبت دیدگاه انجام نشد.'));
    }
  };

  const handleCreateReply = async (parent: StepComment) => {
    const trimmed = replyText.trim();
    if (!trimmed || trimmed.length > MAX_COMMENT_LENGTH || createComment.isPending) return;
    setErrorMessage(null);
    try {
      await createComment.mutateAsync({
        stepId,
        data: {
          text: trimmed,
          kind: 'comment',
          visibility: parent.visibility,
          parentId: parent.id
        }
      });
      setReplyText('');
      setReplyingToId(null);
      await invalidateComments();
    } catch (err) {
      setErrorMessage(getCommentErrorMessage(err, 'ثبت پاسخ انجام نشد.'));
    }
  };

  const handleToggleResolved = async (comment: StepComment) => {
    setErrorMessage(null);
    try {
      await updateComment.mutateAsync({
        commentId: comment.id,
        data: {resolved: !comment.resolved}
      });
      await invalidateComments();
    } catch (err) {
      setErrorMessage(getCommentErrorMessage(err, 'تغییر وضعیت پرسش انجام نشد.'));
    }
  };

  const handleSaveEdit = async (commentId: string, nextText: string): Promise<boolean> => {
    setErrorMessage(null);
    try {
      await updateComment.mutateAsync({
        commentId,
        data: {text: nextText}
      });
      await invalidateComments();
      return true;
    } catch (err) {
      setErrorMessage(getCommentErrorMessage(err, 'ویرایش دیدگاه انجام نشد.'));
      return false;
    }
  };

  const handleDelete = async (commentId: string) => {
    setErrorMessage(null);
    try {
      await deleteComment.mutateAsync({commentId});
      await invalidateComments();
    } catch (err) {
      setErrorMessage(getCommentErrorMessage(err, 'حذف دیدگاه انجام نشد.'));
    }
  };

  const isBusy = updateComment.isPending || deleteComment.isPending;

  const content = (
    <div className="flex flex-col gap-4">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <MessageSquare className="size-4 text-accent" aria-hidden="true" />
          <h3 className={cn('font-black text-ink', compact ? 'text-sm' : 'text-base')}>
            دیدگاه‌ها و پرسش‌های این قدم
          </h3>
          {comments.length > 0 && (
            <span className="text-xs font-semibold text-ink-soft">({toFaNumber(comments.length)})</span>
          )}
        </div>
      </div>

      {errorMessage && (
        <p role="alert" className="rounded-xl bg-danger-soft px-3.5 py-2.5 text-xs font-semibold text-danger">
          {errorMessage}
        </p>
      )}

      {/* Composer */}
      <div className="flex flex-col gap-2.5 rounded-2xl border border-line bg-paper/60 p-3.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          {/* Kind toggle */}
          <div
            role="group"
            aria-label="نوع دیدگاه"
            className="inline-flex rounded-full border border-line bg-surface p-0.5"
          >
            <button
              type="button"
              onClick={() => setKind('comment')}
              className={cn(
                'inline-flex h-7 cursor-pointer items-center gap-1 rounded-full px-3 text-xs font-bold transition',
                kind === 'comment' ? 'bg-ink text-paper' : 'text-ink-soft hover:text-ink'
              )}
            >
              نظر
            </button>
            <button
              type="button"
              onClick={() => setKind('question')}
              className={cn(
                'inline-flex h-7 cursor-pointer items-center gap-1 rounded-full px-3 text-xs font-bold transition',
                kind === 'question' ? 'bg-accent text-on-accent' : 'text-ink-soft hover:text-ink'
              )}
            >
              <HelpCircle className="size-3.5" aria-hidden="true" />
              پرسش
            </button>
          </div>

          {/* Visibility selector (group project) or private note */}
          {isGroupProject ? (
            <div
              role="group"
              aria-label="سطح نمایش"
              className="inline-flex rounded-full border border-line bg-surface p-0.5"
            >
              <button
                type="button"
                onClick={() => setVisibility('everyone')}
                className={cn(
                  'inline-flex h-7 cursor-pointer items-center gap-1 rounded-full px-2.5 text-xs font-bold transition',
                  visibility === 'everyone' ? 'bg-ink text-paper' : 'text-ink-soft hover:text-ink'
                )}
              >
                <Globe className="size-3" aria-hidden="true" />
                همهٔ اعضای گروه
              </button>
              <button
                type="button"
                onClick={() => setVisibility('managers')}
                className={cn(
                  'inline-flex h-7 cursor-pointer items-center gap-1 rounded-full px-2.5 text-xs font-bold transition',
                  visibility === 'managers' ? 'bg-ink text-paper' : 'text-ink-soft hover:text-ink'
                )}
              >
                <Lock className="size-3" aria-hidden="true" />
                فقط مدیران
              </button>
            </div>
          ) : (
            <span className="inline-flex items-center gap-1 text-xs font-medium text-ink-soft">
              <Lock className="size-3" aria-hidden="true" />
              یادداشت‌ها خصوصی‌اند
            </span>
          )}
        </div>

        <textarea
          dir="rtl"
          rows={compact ? 2 : 3}
          maxLength={MAX_COMMENT_LENGTH}
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder={
            kind === 'question'
              ? 'پرسشت دربارهٔ این قدم را بنویس…'
              : 'نظر یا یادداشتت دربارهٔ این قدم را بنویس…'
          }
          className="w-full resize-y rounded-xl border border-line bg-surface p-3 text-sm leading-relaxed text-ink transition outline-none placeholder:text-ink-soft/70 focus:border-ink"
        />

        <div className="flex items-center justify-between gap-2">
          <span className="text-[11px] font-medium text-ink-soft">
            {text.length > 1800 ? `${toFaNumber(text.length)} / ${toFaNumber(MAX_COMMENT_LENGTH)}` : ''}
          </span>
          <Button
            type="button"
            variant={kind === 'question' ? 'accent' : 'primary'}
            size="sm"
            isDisabled={!text.trim() || createComment.isPending}
            onPress={() => void handleCreateTopLevel()}
            className="h-8.5 px-4 text-xs"
          >
            {createComment.isPending ? (
              <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />
            ) : (
              <SendHorizontal className="size-3.5 rotate-180" aria-hidden="true" />
            )}
            {kind === 'question' ? 'ثبت پرسش' : 'ثبت نظر'}
          </Button>
        </div>
      </div>

      {/* Comments list */}
      {commentsQuery.isPending ? (
        <div className="flex flex-col gap-2">
          <div className="h-16 animate-pulse rounded-2xl bg-line/40" />
          <div className="h-14 animate-pulse rounded-2xl bg-line/30" />
        </div>
      ) : commentsQuery.error ? (
        <div className="flex items-center justify-between gap-2 rounded-xl border border-line px-3.5 py-3 text-xs text-ink-soft">
          <span>{getCommentErrorMessage(commentsQuery.error, 'دریافت دیدگاه‌ها انجام نشد.')}</span>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onPress={() => void commentsQuery.refetch()}
            className="h-7 px-2.5 text-xs"
          >
            تلاش دوباره
          </Button>
        </div>
      ) : topLevel.length === 0 ? (
        <p className="py-2 text-xs text-ink-soft">هنوز دیدگاه یا پرسشی برای این قدم ثبت نشده است.</p>
      ) : (
        <div className="flex flex-col gap-3">
          {topLevel.map((comment) => {
            const replies = repliesByParent.get(comment.id) ?? [];
            const isReplying = replyingToId === comment.id;

            return (
              <div key={comment.id} className="flex flex-col gap-2">
                <CommentItem
                  comment={comment}
                  isBusy={isBusy}
                  onReply={() => {
                    setReplyingToId(isReplying ? null : comment.id);
                    setReplyText('');
                  }}
                  onToggleResolved={(c) => void handleToggleResolved(c)}
                  onSaveEdit={handleSaveEdit}
                  onDelete={(id) => void handleDelete(id)}
                />

                {replies.length > 0 && (
                  <div className="flex flex-col gap-2 border-s-2 border-line ps-4 sm:ps-5">
                    {replies.map((reply) => (
                      <CommentItem
                        key={reply.id}
                        comment={reply}
                        isReply
                        isBusy={isBusy}
                        onToggleResolved={(c) => void handleToggleResolved(c)}
                        onSaveEdit={handleSaveEdit}
                        onDelete={(id) => void handleDelete(id)}
                      />
                    ))}
                  </div>
                )}

                {isReplying && (
                  <div className="flex flex-col gap-2 border-s-2 border-accent/50 ps-4 sm:ps-5">
                    <textarea
                      dir="rtl"
                      rows={2}
                      maxLength={MAX_COMMENT_LENGTH}
                      value={replyText}
                      onChange={(e) => setReplyText(e.target.value)}
                      placeholder="پاسخت را بنویس…"
                      className="w-full resize-y rounded-xl border border-line bg-surface p-2.5 text-sm leading-relaxed text-ink outline-none placeholder:text-ink-soft/70 focus:border-ink"
                    />
                    <div className="flex items-center justify-end gap-2">
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onPress={() => {
                          setReplyingToId(null);
                          setReplyText('');
                        }}
                        className="h-7.5 px-2.5 text-xs"
                      >
                        <X className="size-3.5" aria-hidden="true" />
                        انصراف
                      </Button>
                      <Button
                        type="button"
                        variant="primary"
                        size="sm"
                        isDisabled={!replyText.trim() || createComment.isPending}
                        onPress={() => void handleCreateReply(comment)}
                        className="h-7.5 px-3 text-xs"
                      >
                        {createComment.isPending && (
                          <Loader2 className="size-3 animate-spin" aria-hidden="true" />
                        )}
                        ارسال پاسخ
                      </Button>
                    </div>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );

  if (compact) {
    return content;
  }

  return <Card className="p-5 sm:p-6">{content}</Card>;
};
