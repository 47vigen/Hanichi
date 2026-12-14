import {useQueryClient} from '@tanstack/react-query';
import {createFileRoute, Link} from '@tanstack/react-router';
import {
  AlertCircle,
  ArrowRight,
  CheckCircle2,
  Clock,
  Layers,
  Loader2,
  PauseCircle,
  Pencil,
  PlayCircle,
  Plus,
  RefreshCw,
  Sparkles,
  Trash2,
  X
} from 'lucide-react';
import {useMemo, useState} from 'react';
import {cn} from 'tailwind-variants';

import {useGetAssessment} from '@API/Proxy/endpoints/assessment/assessment';
import {
  getGetReviewQueueQueryKey,
  getListCardsQueryKey,
  useCreateCard,
  useDeleteCard,
  useListCards,
  useUpdateCard
} from '@API/Proxy/endpoints/practice/practice';
import {useGetProject} from '@API/Proxy/endpoints/projects/projects';
import {getGetTodayQueryKey} from '@API/Proxy/endpoints/today/today';
import type {Card as Flashcard, CardKind, CardState} from '@API/Proxy/types';
import {AiErrorBanner} from '@Practice/components/AiErrorBanner';
import {CARD_SOURCE_META, CARD_STATE_META, CARDS_COPY, REVIEW_COPY} from '@Practice/constants';
import {useGenerateCardsBatch} from '@Practice/hooks';
import {formatCardDueFa} from '@Practice/utils/interval';
import {MarkdownContent} from '@Reader/components/MarkdownContent';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Chip} from '@components/ui/Chip';
import {Dialog} from '@components/ui/Dialog';
import {toFaNumber} from '@utils/number';

import {CardFormDialog} from './components/CardFormDialog';
import {GenerateCardsDialog} from './components/GenerateCardsDialog';

export const Route = createFileRoute('/_protected/_page/projects/$projectId/cards')({
  component: ProjectCardsPage
});

type StateFilter = 'all' | CardState;

const STATE_FILTERS: readonly StateFilter[] = ['all', 'new', 'learning', 'review', 'relearning'];

function ProjectCardsPage() {
  const {projectId} = Route.useParams();
  const queryClient = useQueryClient();

  const [stateFilter, setStateFilter] = useState<StateFilter>('all');
  const [formOpen, setFormOpen] = useState(false);
  const [editingCard, setEditingCard] = useState<Flashcard | null>(null);
  const [deletingCard, setDeletingCard] = useState<Flashcard | null>(null);
  const [aiDialogOpen, setAiDialogOpen] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);

  const projectQuery = useGetProject(projectId);
  const projectTitle = projectQuery.data?.status === 200 ? projectQuery.data.data.title : undefined;

  const cardsQuery = useListCards(projectId);
  const cards = useMemo(
    () => (cardsQuery.data?.status === 200 ? cardsQuery.data.data : []),
    [cardsQuery.data]
  );

  const assessmentQuery = useGetAssessment(projectId, {
    query: {retry: (failureCount, error) => error.status !== 404 && failureCount < 2}
  });
  const concepts = useMemo(() => {
    if (assessmentQuery.data?.status !== 200) return [];
    return [...assessmentQuery.data.data.concepts].sort((a, b) => a.position - b.position);
  }, [assessmentQuery.data]);

  const createMutation = useCreateCard();
  const updateMutation = useUpdateCard();
  const deleteMutation = useDeleteCard();
  const aiBatch = useGenerateCardsBatch(projectId);

  const invalidateAll = () => {
    void queryClient.invalidateQueries({queryKey: getListCardsQueryKey(projectId)});
    void queryClient.invalidateQueries({queryKey: getGetReviewQueueQueryKey()});
    void queryClient.invalidateQueries({queryKey: getGetTodayQueryKey()});
  };

  const filteredCards = useMemo(() => {
    if (stateFilter === 'all') return cards;
    return cards.filter((card) => card.state === stateFilter);
  }, [cards, stateFilter]);

  const countByState = useMemo(() => {
    const counts: Record<StateFilter, number> = {
      all: cards.length,
      new: 0,
      learning: 0,
      review: 0,
      relearning: 0
    };
    for (const card of cards) {
      counts[card.state] += 1;
    }
    return counts;
  }, [cards]);

  const openCreateDialog = () => {
    setEditingCard(null);
    setFormError(null);
    setFormOpen(true);
  };

  const openEditDialog = (card: Flashcard) => {
    setEditingCard(card);
    setFormError(null);
    setFormOpen(true);
  };

  const handleSaveCard = async (values: {kind: CardKind; front: string; back: string}) => {
    setFormError(null);
    try {
      if (editingCard) {
        await updateMutation.mutateAsync({
          cardId: editingCard.id,
          data: {front: values.front, back: values.back}
        });
      } else {
        await createMutation.mutateAsync({
          projectId,
          data: {kind: values.kind, front: values.front, back: values.back}
        });
      }
      setFormOpen(false);
      setEditingCard(null);
      invalidateAll();
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'ذخیره‌ی کارت انجام نشد.');
    }
  };

  const handleToggleSuspend = async (card: Flashcard) => {
    await updateMutation.mutateAsync({
      cardId: card.id,
      data: {suspended: !card.suspended}
    });
    invalidateAll();
  };

  const handleConfirmDelete = async () => {
    if (!deletingCard) return;
    await deleteMutation.mutateAsync({cardId: deletingCard.id});
    setDeletingCard(null);
    invalidateAll();
  };

  const handleGenerateAi = (conceptKeys: string[]) => {
    void aiBatch.generate(conceptKeys.length > 0 ? {conceptKeys, count: 10} : {count: 10});
  };

  const isGenerating = aiBatch.phase === 'submitting' || aiBatch.phase === 'pending';

  return (
    <section className="flex flex-col gap-7 lg:gap-8">
      {/* Header */}
      <header className="flex flex-col gap-4">
        <Link
          to="/projects/$projectId"
          params={{projectId}}
          className="inline-flex w-fit items-center gap-1.5 text-sm font-semibold text-ink-soft transition hover:text-ink"
        >
          <ArrowRight className="size-4" />
          {CARDS_COPY.backToProject}
        </Link>

        <div className="flex flex-wrap items-end justify-between gap-4">
          <div className="flex flex-col gap-1">
            {projectTitle && (
              <p className="text-sm font-semibold text-ink-soft">
                <BidiText>{projectTitle}</BidiText>
              </p>
            )}
            <h1 className="text-3xl font-black tracking-tight text-ink sm:text-4xl">
              {CARDS_COPY.pageTitle}
              {!cardsQuery.isPending && (
                <span className="ms-2 text-lg font-bold text-ink-soft">({toFaNumber(cards.length)})</span>
              )}
            </h1>
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            {cards.length > 0 && (
              <Link
                to="/review"
                search={{projectId}}
                className="inline-flex h-10 items-center justify-center gap-2 rounded-full border border-line bg-surface px-4 text-sm font-bold text-ink transition hover:border-ink/40"
              >
                <Layers className="size-4" />
                {CARDS_COPY.startReview}
              </Link>
            )}

            <Button
              type="button"
              variant="outline"
              size="sm"
              isDisabled={isGenerating}
              onPress={() => setAiDialogOpen(true)}
              className="h-10"
            >
              {isGenerating ? <Loader2 className="size-4 animate-spin" /> : <Sparkles className="size-4" />}
              {CARDS_COPY.generateAi}
            </Button>

            <Button type="button" variant="primary" size="sm" onPress={openCreateDialog} className="h-10">
              <Plus className="size-4" />
              {CARDS_COPY.addCard}
            </Button>
          </div>
        </div>
      </header>

      {/* AI Batch Status Banner */}
      {isGenerating && (
        <Card className="flex items-center gap-3.5 border-accent/35 bg-accent-soft/35 p-4 sm:p-5">
          <Loader2 className="size-5 shrink-0 animate-spin text-accent" />
          <div className="flex flex-col gap-0.5">
            <p className="text-sm font-bold text-ink">{CARDS_COPY.aiGeneratingTitle}</p>
            <p className="text-xs text-ink-soft">{CARDS_COPY.aiGeneratingSubtitle}</p>
          </div>
        </Card>
      )}

      {aiBatch.phase === 'ready' && aiBatch.batch && (
        <Card className="flex items-center justify-between gap-3 border-emerald-200 bg-success-soft/60 p-4">
          <div className="flex items-center gap-2.5 text-sm font-bold text-success">
            <CheckCircle2 className="size-4.5 shrink-0" />
            <span>
              {toFaNumber(aiBatch.batch.cards.length)} {CARDS_COPY.aiReadyPrefix}
            </span>
          </div>
          <button
            type="button"
            onClick={aiBatch.reset}
            aria-label="بستن"
            className="grid size-7 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-black/5 hover:text-ink"
          >
            <X className="size-4" />
          </button>
        </Card>
      )}

      {aiBatch.phase === 'failed' && (
        <AiErrorBanner error={aiBatch.error} message={aiBatch.errorMessage ?? CARDS_COPY.aiFailedTitle} />
      )}

      {/* State filter chips */}
      {!cardsQuery.isPending && cards.length > 0 && (
        <div className="flex flex-wrap items-center gap-2" role="group" aria-label="فیلتر وضعیت کارت">
          {STATE_FILTERS.map((state) => {
            const count = countByState[state];
            const label = state === 'all' ? CARDS_COPY.filterAll : CARD_STATE_META[state].label;
            const active = stateFilter === state;
            return (
              <Chip
                key={state}
                variant={active ? 'selected' : 'subtle'}
                onPress={() => setStateFilter(state)}
              >
                <span>{label}</span>
                <span className="text-xs opacity-70">{toFaNumber(count)}</span>
              </Chip>
            );
          })}
        </div>
      )}

      {/* Loading */}
      {cardsQuery.isPending && (
        <div className="grid gap-4 md:grid-cols-2">
          <Card className="h-44 animate-pulse bg-surface/70" />
          <Card className="h-44 animate-pulse bg-surface/70" />
          <Card className="h-44 animate-pulse bg-surface/70" />
          <Card className="h-44 animate-pulse bg-surface/70" />
        </div>
      )}

      {/* Error */}
      {!cardsQuery.isPending && cardsQuery.error && (
        <Card className="flex flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h2 className="font-bold">دریافت فلش‌کارت‌ها انجام نشد</h2>
          </div>
          <p className="text-sm text-ink-soft">{cardsQuery.error.message}</p>
          <Button type="button" variant="outline" size="sm" onPress={() => void cardsQuery.refetch()}>
            <RefreshCw className="size-3.5" />
            {REVIEW_COPY.retry}
          </Button>
        </Card>
      )}

      {/* Empty state */}
      {!cardsQuery.isPending && !cardsQuery.error && cards.length === 0 && (
        <Card className="flex flex-col items-start gap-4 p-7 sm:p-9">
          <h2 className="text-xl font-black tracking-tight text-ink">{CARDS_COPY.emptyTitle}</h2>
          <p className="max-w-prose text-sm leading-relaxed text-ink-soft">{CARDS_COPY.emptyDescription}</p>
          <div className="flex flex-wrap items-center gap-2.5 pt-1">
            <Button type="button" variant="primary" size="sm" onPress={openCreateDialog}>
              <Plus className="size-4" />
              {CARDS_COPY.addCard}
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              isDisabled={isGenerating}
              onPress={() => setAiDialogOpen(true)}
            >
              <Sparkles className="size-4" />
              {CARDS_COPY.generateAi}
            </Button>
          </div>
        </Card>
      )}

      {/* Filtered empty */}
      {!cardsQuery.isPending && !cardsQuery.error && cards.length > 0 && filteredCards.length === 0 && (
        <Card className="p-8 text-center">
          <p className="text-sm text-ink-soft">{CARDS_COPY.emptyFiltered}</p>
        </Card>
      )}

      {/* Cards grid */}
      {!cardsQuery.isPending && !cardsQuery.error && filteredCards.length > 0 && (
        <div className="grid gap-4 md:grid-cols-2">
          {filteredCards.map((card) => {
            const stateMeta = CARD_STATE_META[card.state];
            const sourceMeta = CARD_SOURCE_META[card.source];
            const dueText = formatCardDueFa(card.due);

            return (
              <Card
                key={card.id}
                className={cn(
                  'flex flex-col justify-between gap-4 p-5 sm:p-6',
                  card.suspended && 'opacity-65'
                )}
              >
                <div className="flex flex-col gap-3.5">
                  {/* Badges */}
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex flex-wrap items-center gap-1.5">
                      <Badge variant={stateMeta.tone}>{stateMeta.label}</Badge>
                      <Badge variant={sourceMeta.tone}>{sourceMeta.label}</Badge>
                      {card.suspended && <Badge variant="neutral">{CARDS_COPY.suspendedBadge}</Badge>}
                      {card.conceptTitle && (
                        <Badge variant="neutral">
                          <BidiText>{card.conceptTitle}</BidiText>
                        </Badge>
                      )}
                    </div>

                    <div className="flex items-center gap-0.5">
                      <button
                        type="button"
                        title={CARDS_COPY.editAction}
                        aria-label={CARDS_COPY.editAction}
                        onClick={() => openEditDialog(card)}
                        className="grid size-8 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-ink/5 hover:text-ink"
                      >
                        <Pencil className="size-3.5" />
                      </button>
                      <button
                        type="button"
                        title={card.suspended ? CARDS_COPY.unsuspendAction : CARDS_COPY.suspendAction}
                        aria-label={card.suspended ? CARDS_COPY.unsuspendAction : CARDS_COPY.suspendAction}
                        disabled={updateMutation.isPending}
                        onClick={() => void handleToggleSuspend(card)}
                        className="grid size-8 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-ink/5 hover:text-ink disabled:opacity-40"
                      >
                        {card.suspended ? (
                          <PlayCircle className="size-3.5" />
                        ) : (
                          <PauseCircle className="size-3.5" />
                        )}
                      </button>
                      <button
                        type="button"
                        title={CARDS_COPY.deleteAction}
                        aria-label={CARDS_COPY.deleteAction}
                        onClick={() => setDeletingCard(card)}
                        className="grid size-8 cursor-pointer place-items-center rounded-full text-ink-soft transition hover:bg-danger-soft hover:text-danger"
                      >
                        <Trash2 className="size-3.5" />
                      </button>
                    </div>
                  </div>

                  {/* Front */}
                  <div className="text-sm [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                    <MarkdownContent
                      content={card.front}
                      clozeMode={card.kind === 'cloze' ? 'revealed' : undefined}
                    />
                  </div>

                  {/* Back */}
                  {card.back.trim() && (
                    <div className="border-t border-line/70 pt-3 text-sm text-ink-soft [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                      <MarkdownContent content={card.back} />
                    </div>
                  )}
                </div>

                {/* Footer meta */}
                <div className="flex items-center justify-between gap-2 border-t border-line/60 pt-3 text-xs text-ink-soft">
                  <span className="inline-flex items-center gap-1.5">
                    <Clock className="size-3.5" />
                    <span>
                      {CARDS_COPY.dueLabel} {dueText}
                    </span>
                  </span>
                </div>
              </Card>
            );
          })}
        </div>
      )}

      <CardFormDialog
        isOpen={formOpen}
        onOpenChange={setFormOpen}
        editingCard={editingCard}
        isSubmitting={createMutation.isPending || updateMutation.isPending}
        errorMessage={formError}
        onSubmit={(values) => void handleSaveCard(values)}
      />

      <GenerateCardsDialog
        isOpen={aiDialogOpen}
        onOpenChange={setAiDialogOpen}
        concepts={concepts}
        isSubmitting={isGenerating}
        onGenerate={handleGenerateAi}
      />

      <Dialog
        isOpen={Boolean(deletingCard)}
        onOpenChange={(open) => {
          if (!open) setDeletingCard(null);
        }}
        title={REVIEW_COPY.deleteConfirmTitle}
        description={REVIEW_COPY.deleteConfirmDescription}
      >
        <div className="flex justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={deleteMutation.isPending}
            onPress={() => setDeletingCard(null)}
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
    </section>
  );
}
