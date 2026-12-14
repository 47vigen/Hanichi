import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link} from '@tanstack/react-router';
import {AlertCircle, ArrowRight, Check, Layers, RefreshCw, Sparkles} from 'lucide-react';
import {useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getGetReviewQueueQueryKey,
  getListCardsQueryKey,
  useDeleteCard,
  useGetReviewQueue,
  useReviewCard,
  useUpdateCard
} from '@API/Proxy/endpoints/practice/practice';
import {getGetTodayQueryKey} from '@API/Proxy/endpoints/today/today';
import type {Rating, ReviewCard} from '@API/Proxy/types';
import {CardEditorFields} from '@Practice/components/CardEditorFields';
import {CARD_STATE_META, RATING_OPTIONS, REVIEW_COPY} from '@Practice/constants';
import {formatIntervalFa} from '@Practice/utils/interval';
import {MarkdownContent} from '@Reader/components/MarkdownContent';
import {useReaderSettings} from '@Reader/hooks';
import {buildReaderStyleVars} from '@Reader/utils/themes';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Dialog} from '@components/ui/Dialog';
import {ProgressBar} from '@components/ui/ProgressBar';
import {AppBar} from '@components/widget/AppBar';
import {getUserTimeZone} from '@utils/date';
import {toFaNumber} from '@utils/number';

import {CardActionMenu} from './components/CardActionMenu';

type ReviewSearch = {
  projectId?: string;
};

export const Route = createFileRoute('/_protected/_focus/review')({
  validateSearch: (search: Record<string, unknown>): ReviewSearch => ({
    projectId: typeof search.projectId === 'string' && search.projectId ? search.projectId : undefined
  }),
  component: ReviewPage
});

const MAX_DURATION_MS = 3_600_000;

const RATING_BUTTON_STYLES: Record<Rating, string> = {
  again: 'border-danger/35 bg-danger-soft/50 text-danger hover:border-danger hover:bg-danger-soft',
  hard: 'border-line bg-surface text-ink hover:border-ink/40 hover:bg-paper',
  good: 'border-accent/45 bg-accent-soft/60 text-accent hover:border-accent hover:bg-accent-soft',
  easy: 'border-emerald-300 bg-success-soft/70 text-success hover:border-emerald-500 hover:bg-success-soft'
};

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  const tag = target.tagName;
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable;
}

function ReviewPage() {
  const {projectId} = Route.useSearch();
  const queryClient = useQueryClient();
  const tz = useMemo(() => getUserTimeZone(), []);
  const {settings} = useReaderSettings();
  const readerStyle = useMemo(() => buildReaderStyleVars(settings), [settings]);

  const queueQuery = useGetReviewQueue({projectId, tz}, {query: {refetchOnWindowFocus: false, staleTime: 0}});

  const reviewMutation = useReviewCard();
  const updateMutation = useUpdateCard();
  const deleteMutation = useDeleteCard();

  const queue = queueQuery.data?.status === 200 ? queueQuery.data.data : undefined;

  const [dismissedIds, setDismissedIds] = useState<string[]>([]);
  const [editedCards, setEditedCards] = useState<Record<string, {front: string; back: string}>>({});
  const [reviewedCount, setReviewedCount] = useState(0);
  const [flipped, setFlipped] = useState(false);
  const [editing, setEditing] = useState(false);
  const [editFront, setEditFront] = useState('');
  const [editBack, setEditBack] = useState('');
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [intervalNowMs, setIntervalNowMs] = useState(() => Date.now());

  const cardShownAtRef = useRef<number | null>(null);

  const dismissedSet = useMemo(() => new Set(dismissedIds), [dismissedIds]);

  const remainingCards = useMemo<ReviewCard[]>(() => {
    if (!queue) return [];
    return queue.cards
      .filter((card) => !dismissedSet.has(card.id))
      .map((card) => {
        const patch = editedCards[card.id];
        return patch ? {...card, front: patch.front, back: patch.back} : card;
      });
  }, [dismissedSet, editedCards, queue]);

  const currentCard = remainingCards[0] ?? null;
  const currentCardId = currentCard?.id ?? null;

  useEffect(() => {
    cardShownAtRef.current = Date.now();
  }, [currentCardId]);

  const initialTotal = queue ? queue.dueCount + queue.newCount : 0;
  const remainingTotal = Math.max(remainingCards.length, initialTotal - dismissedIds.length);
  const progressDone = Math.min(initialTotal, dismissedIds.length);

  const invalidatePracticeCaches = useCallback(
    (cardProjectId?: string) => {
      void queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()});
      void queryClient.invalidateQueries({queryKey: getGetReviewQueueQueryKey()});
      if (cardProjectId) {
        void queryClient.invalidateQueries({queryKey: getListCardsQueryKey(cardProjectId)});
      }
    },
    [queryClient]
  );

  const advanceCard = useCallback((cardId: string) => {
    setDismissedIds((prev) => (prev.includes(cardId) ? prev : [...prev, cardId]));
    setFlipped(false);
    setEditing(false);
    setActionError(null);
  }, []);

  const handleRate = useCallback(
    async (rating: Rating) => {
      if (!currentCard || reviewMutation.isPending) return;
      setActionError(null);
      const elapsed =
        cardShownAtRef.current !== null
          ? Math.max(0, Math.min(MAX_DURATION_MS, Date.now() - cardShownAtRef.current))
          : 0;

      try {
        await reviewMutation.mutateAsync({
          cardId: currentCard.id,
          data: {rating, durationMs: elapsed}
        });
        setReviewedCount((c) => c + 1);
        advanceCard(currentCard.id);
        invalidatePracticeCaches(currentCard.projectId);
      } catch (err) {
        setActionError(err instanceof Error ? err.message : 'ثبت مرور انجام نشد.');
      }
    },
    [advanceCard, currentCard, invalidatePracticeCaches, reviewMutation]
  );

  const handleStartEdit = useCallback(() => {
    if (!currentCard) return;
    setEditFront(currentCard.front);
    setEditBack(currentCard.back);
    setEditing(true);
    setActionError(null);
  }, [currentCard]);

  const handleSaveEdit = useCallback(async () => {
    if (!currentCard || updateMutation.isPending) return;
    const trimmedFront = editFront.trim();
    if (!trimmedFront) return;
    setActionError(null);

    try {
      const res = await updateMutation.mutateAsync({
        cardId: currentCard.id,
        data: {front: trimmedFront, back: editBack.trim()}
      });
      if (res.status === 200) {
        setEditedCards((prev) => ({
          ...prev,
          [currentCard.id]: {front: res.data.front, back: res.data.back}
        }));
      }
      setEditing(false);
      invalidatePracticeCaches(currentCard.projectId);
    } catch (err) {
      setActionError(err instanceof Error ? err.message : 'ذخیره‌ی تغییرات انجام نشد.');
    }
  }, [currentCard, editBack, editFront, invalidatePracticeCaches, updateMutation]);

  const handleSuspend = useCallback(async () => {
    if (!currentCard || updateMutation.isPending) return;
    setActionError(null);

    try {
      await updateMutation.mutateAsync({
        cardId: currentCard.id,
        data: {suspended: true}
      });
      advanceCard(currentCard.id);
      invalidatePracticeCaches(currentCard.projectId);
    } catch (err) {
      setActionError(err instanceof Error ? err.message : 'تعلیق کارت انجام نشد.');
    }
  }, [advanceCard, currentCard, invalidatePracticeCaches, updateMutation]);

  const handleConfirmDelete = useCallback(async () => {
    if (!currentCard || deleteMutation.isPending) return;
    setActionError(null);

    try {
      await deleteMutation.mutateAsync({cardId: currentCard.id});
      setDeleteDialogOpen(false);
      advanceCard(currentCard.id);
      invalidatePracticeCaches(currentCard.projectId);
    } catch (err) {
      setActionError(err instanceof Error ? err.message : 'حذف کارت انجام نشد.');
    }
  }, [advanceCard, currentCard, deleteMutation, invalidatePracticeCaches]);

  // Keyboard shortcuts: Space to reveal, 1–4 to rate.
  useEffect(() => {
    if (!currentCard || editing || deleteDialogOpen) return;

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.metaKey || event.ctrlKey || event.altKey) return;
      if (isEditableElement(event.target)) return;

      if (!flipped && (event.code === 'Space' || event.key === ' ')) {
        event.preventDefault();
        setIntervalNowMs(Date.now());
        setFlipped(true);
        return;
      }

      if (flipped && !reviewMutation.isPending) {
        const match = RATING_OPTIONS.find(
          (opt) => opt.shortcut === event.key || opt.shortcutFa === event.key
        );
        if (match) {
          event.preventDefault();
          void handleRate(match.rating);
        }
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [currentCard, deleteDialogOpen, editing, flipped, handleRate, reviewMutation.isPending]);

  const backLink = projectId ? (
    <Link
      to="/projects/$projectId"
      params={{projectId}}
      className="inline-flex shrink-0 items-center gap-1.5 text-sm font-semibold text-ink-soft transition hover:text-ink"
    >
      <ArrowRight className="size-4" />
      {REVIEW_COPY.backToProject}
    </Link>
  ) : (
    <Link
      to="/"
      className="inline-flex shrink-0 items-center gap-1.5 text-sm font-semibold text-ink-soft transition hover:text-ink"
    >
      <ArrowRight className="size-4" />
      {REVIEW_COPY.backToToday}
    </Link>
  );

  const isFinished = Boolean(queue && !currentCard && reviewedCount > 0);
  const isEmpty = Boolean(queue && !currentCard && reviewedCount === 0);

  return (
    <div className="flex min-h-dvh flex-col bg-paper">
      <AppBar containerClassName="max-w-6xl lg:px-10" back={backLink} title={REVIEW_COPY.pageTitle} />

      <main className="mx-auto flex w-full max-w-6xl flex-1 flex-col justify-center px-4 py-8 sm:px-6 sm:py-10 lg:px-10">
        {queueQuery.isPending && (
          <div className="mx-auto flex w-full max-w-2xl flex-col gap-5">
            <div className="h-3 w-full animate-pulse rounded-full bg-line/60" />
            <Card className="h-72 animate-pulse bg-surface/70" />
            <div className="h-12 w-full animate-pulse rounded-full bg-line/60" />
          </div>
        )}

        {!queueQuery.isPending && (queueQuery.error || !queue) && (
          <Card className="mx-auto flex w-full max-w-xl flex-col items-start gap-4 p-6">
            <div className="flex items-center gap-2 text-danger">
              <AlertCircle className="size-5 shrink-0" />
              <h1 className="font-bold">{REVIEW_COPY.loadErrorTitle}</h1>
            </div>
            {queueQuery.error && <p className="text-sm text-ink-soft">{queueQuery.error.message}</p>}
            <Button type="button" variant="outline" size="sm" onPress={() => void queueQuery.refetch()}>
              <RefreshCw className="size-3.5" />
              {REVIEW_COPY.retry}
            </Button>
          </Card>
        )}

        {!queueQuery.isPending && isEmpty && (
          <Card className="mx-auto flex w-full max-w-xl flex-col items-center gap-5 px-6 py-12 text-center sm:px-10">
            <span className="grid size-14 place-items-center rounded-full bg-paper text-ink-soft ring-1 ring-line">
              <Layers className="size-6" />
            </span>
            <div className="flex flex-col gap-2">
              <h1 className="text-2xl font-black tracking-tight text-ink">{REVIEW_COPY.emptyTitle}</h1>
              <p className="max-w-md text-sm leading-relaxed text-ink-soft">{REVIEW_COPY.emptyDescription}</p>
            </div>
            <div className="flex flex-wrap items-center justify-center gap-3 pt-1">
              <Link
                to="/"
                className="inline-flex h-11 items-center justify-center rounded-full bg-ink px-6 text-sm font-bold text-paper transition hover:bg-ink/90"
              >
                {REVIEW_COPY.emptyBackToday}
              </Link>
              {projectId && (
                <Link
                  to="/projects/$projectId/cards"
                  params={{projectId}}
                  className="inline-flex h-11 items-center justify-center rounded-full border border-line bg-surface px-5 text-sm font-bold text-ink transition hover:border-ink/40"
                >
                  {REVIEW_COPY.emptyViewCards}
                </Link>
              )}
            </div>
          </Card>
        )}

        {!queueQuery.isPending && isFinished && (
          <Card className="mx-auto flex w-full max-w-xl flex-col items-center gap-6 px-6 py-12 text-center sm:px-10">
            <span className="grid size-16 place-items-center rounded-full bg-success-soft text-success">
              <Sparkles className="size-7" />
            </span>
            <div className="flex flex-col gap-2">
              <h1 className="text-2xl font-black tracking-tight text-ink sm:text-3xl">
                {REVIEW_COPY.doneTitle}
              </h1>
              <p className="max-w-md text-base leading-relaxed text-ink-soft">
                {REVIEW_COPY.doneReviewedPrefix}{' '}
                <strong className="font-black text-ink">{toFaNumber(reviewedCount)}</strong>{' '}
                {REVIEW_COPY.doneReviewedSuffix}
              </p>
            </div>
            <div className="flex flex-wrap items-center justify-center gap-3 pt-1">
              <Link
                to="/"
                className="inline-flex h-12 items-center justify-center rounded-full bg-ink px-7 text-sm font-bold text-paper transition hover:bg-ink/90"
              >
                {REVIEW_COPY.doneBackToday}
              </Link>
              {projectId && (
                <Link
                  to="/projects/$projectId/cards"
                  params={{projectId}}
                  className="inline-flex h-12 items-center justify-center rounded-full border border-line bg-surface px-6 text-sm font-bold text-ink transition hover:border-ink/40"
                >
                  {REVIEW_COPY.doneViewCards}
                </Link>
              )}
            </div>
          </Card>
        )}

        {!queueQuery.isPending && currentCard && (
          <div className="mx-auto flex w-full max-w-2xl flex-col gap-6 lg:max-w-3xl">
            {/* Slim progress bar */}
            <header className="flex flex-col gap-2.5">
              <div className="flex items-center justify-between gap-3 text-xs font-bold text-ink-soft">
                <span>
                  {toFaNumber(remainingTotal)} {REVIEW_COPY.remainingSuffix}
                </span>
                <span className="truncate">
                  <BidiText>{currentCard.projectTitle}</BidiText>
                </span>
              </div>
              <ProgressBar
                aria-label="پیشرفت مرور"
                value={progressDone}
                maxValue={Math.max(1, initialTotal)}
                size="xs"
                tone="accent"
              />
            </header>

            {/* Main flashcard */}
            <Card className="flex min-h-80 flex-col justify-between gap-6 p-6 sm:p-9">
              <div className="flex items-center justify-between gap-3">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant={CARD_STATE_META[currentCard.state].tone}>
                    {CARD_STATE_META[currentCard.state].label}
                  </Badge>
                  {currentCard.conceptTitle && (
                    <Badge variant="neutral">
                      <BidiText>{currentCard.conceptTitle}</BidiText>
                    </Badge>
                  )}
                </div>

                {!editing && (
                  <CardActionMenu
                    disabled={
                      reviewMutation.isPending || updateMutation.isPending || deleteMutation.isPending
                    }
                    onEdit={handleStartEdit}
                    onSuspend={() => void handleSuspend()}
                    onDelete={() => setDeleteDialogOpen(true)}
                  />
                )}
              </div>

              {editing ? (
                <div className="flex flex-col gap-5">
                  <CardEditorFields
                    kind={currentCard.kind}
                    front={editFront}
                    onFrontChange={setEditFront}
                    back={editBack}
                    onBackChange={setEditBack}
                  />
                  <div className="flex items-center justify-end gap-2">
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      isDisabled={updateMutation.isPending}
                      onPress={() => setEditing(false)}
                    >
                      {REVIEW_COPY.cancel}
                    </Button>
                    <Button
                      type="button"
                      variant="primary"
                      size="sm"
                      isDisabled={updateMutation.isPending || !editFront.trim()}
                      onPress={() => void handleSaveEdit()}
                    >
                      <Check className="size-4" />
                      {updateMutation.isPending ? REVIEW_COPY.saving : REVIEW_COPY.save}
                    </Button>
                  </div>
                </div>
              ) : (
                <div
                  style={readerStyle}
                  className="flex flex-1 flex-col justify-center gap-6 py-2 [font-family:var(--reader-font)]"
                >
                  <div className="[&>*>*:first-child]:mt-0 [&>*>*:last-child]:mb-0">
                    <MarkdownContent
                      content={currentCard.front}
                      readerMode
                      clozeMode={currentCard.kind === 'cloze' ? (flipped ? 'revealed' : 'hidden') : undefined}
                    />
                  </div>

                  {flipped && currentCard.back.trim() && (
                    <div className="border-t border-line pt-6 [&>*>*:first-child]:mt-0 [&>*>*:last-child]:mb-0">
                      <MarkdownContent content={currentCard.back} readerMode />
                    </div>
                  )}
                </div>
              )}

              {actionError && (
                <p role="alert" className="text-xs font-semibold text-danger">
                  {actionError}
                </p>
              )}
            </Card>

            {/* Primary action bar: Show Answer OR Rating buttons */}
            {!editing &&
              (!flipped ? (
                <div className="flex flex-col items-center gap-2">
                  <Button
                    type="button"
                    variant="primary"
                    size="lg"
                    block
                    onPress={() => {
                      setIntervalNowMs(Date.now());
                      setFlipped(true);
                    }}
                    className="max-w-md"
                  >
                    {REVIEW_COPY.showAnswer}
                  </Button>
                  <span className="text-xs text-ink-soft">{REVIEW_COPY.spaceHint}</span>
                </div>
              ) : (
                <div className="flex flex-col gap-3">
                  <p className="text-center text-xs font-semibold text-ink-soft">{REVIEW_COPY.ratePrompt}</p>
                  <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
                    {RATING_OPTIONS.map((opt) => {
                      const intervalText = formatIntervalFa(currentCard.intervals[opt.rating], intervalNowMs);
                      return (
                        <button
                          key={opt.rating}
                          type="button"
                          disabled={reviewMutation.isPending}
                          onClick={() => void handleRate(opt.rating)}
                          className={cn(
                            'flex cursor-pointer flex-col items-center gap-1 rounded-2xl border-2 px-3 py-3.5 transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30 disabled:cursor-not-allowed disabled:opacity-50',
                            RATING_BUTTON_STYLES[opt.rating]
                          )}
                        >
                          <div className="flex items-center gap-1.5">
                            <span className="text-base font-black">{opt.label}</span>
                            <kbd className="hidden rounded-md bg-black/5 px-1.5 py-0.5 font-mono text-[10px] font-bold opacity-70 sm:inline">
                              {opt.shortcutFa}
                            </kbd>
                          </div>
                          {intervalText && (
                            <span className="text-xs font-semibold opacity-80">{intervalText}</span>
                          )}
                        </button>
                      );
                    })}
                  </div>
                </div>
              ))}
          </div>
        )}
      </main>

      <Dialog
        isOpen={deleteDialogOpen}
        onOpenChange={setDeleteDialogOpen}
        title={REVIEW_COPY.deleteConfirmTitle}
        description={REVIEW_COPY.deleteConfirmDescription}
      >
        <div className="flex justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={deleteMutation.isPending}
            onPress={() => setDeleteDialogOpen(false)}
          >
            {REVIEW_COPY.cancel}
          </Button>
          <Button
            type="button"
            variant="accent"
            size="sm"
            isDisabled={deleteMutation.isPending}
            onPress={() => void handleConfirmDelete()}
          >
            {REVIEW_COPY.deleteConfirmAction}
          </Button>
        </div>
      </Dialog>
    </div>
  );
}
