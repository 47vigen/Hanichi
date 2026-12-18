import {useQueryClient} from '@tanstack/react-query';
import {Award, Sparkles} from 'lucide-react';
import {useCallback, useMemo, useRef, useState} from 'react';

import {getListBadgesQueryKey, useListBadges, useMarkBadgeSeen} from '@API/Proxy/endpoints/progress/progress';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Dialog} from '@components/ui/Dialog';
import {getUserTimeZone} from '@utils/date';
import {toFaNumber} from '@utils/number';

/**
 * Watches for unseen newly unlocked learner badges and celebrates them one by one.
 * Mount inside the protected layout so unlocks from any study page are celebrated smoothly.
 */
export const BadgeUnlockWatcher = () => {
  const queryClient = useQueryClient();
  const tz = useMemo(() => getUserTimeZone(), []);

  const badgesQuery = useListBadges(
    {tz},
    {
      query: {
        staleTime: 60_000,
        refetchOnWindowFocus: true
      }
    }
  );

  const [dismissedKeys, setDismissedKeys] = useState<Set<string>>(() => new Set());
  const [completedInBatch, setCompletedInBatch] = useState(0);
  const markingKeysRef = useRef<Set<string>>(new Set());

  const markSeenMutation = useMarkBadgeSeen({
    mutation: {
      onSettled: () => {
        void queryClient.invalidateQueries({queryKey: getListBadgesQueryKey()});
      }
    }
  });

  const newlyUnlocked = useMemo(
    () => (badgesQuery.data?.status === 200 ? badgesQuery.data.data.newlyUnlocked : []),
    [badgesQuery.data]
  );

  const pendingBadges = useMemo(
    () => newlyUnlocked.filter((item) => !dismissedKeys.has(item.key)),
    [newlyUnlocked, dismissedKeys]
  );

  const currentBadge = pendingBadges[0] ?? null;

  const acknowledgeCurrent = useCallback(() => {
    if (!currentBadge) return;
    const badgeKey = currentBadge.key;
    if (markingKeysRef.current.has(badgeKey)) return;

    markingKeysRef.current.add(badgeKey);
    const isLastInQueue = pendingBadges.length <= 1;

    setDismissedKeys((prev) => {
      const next = new Set(prev);
      next.add(badgeKey);
      return next;
    });
    setCompletedInBatch((prev) => (isLastInQueue ? 0 : prev + 1));

    markSeenMutation.mutate(
      {badgeKey},
      {
        onSettled: () => {
          markingKeysRef.current.delete(badgeKey);
        }
      }
    );
  }, [currentBadge, pendingBadges.length, markSeenMutation]);

  if (!currentBadge) return null;

  const hasMore = pendingBadges.length > 1;
  const displayTotal = completedInBatch + pendingBadges.length;
  const displayStep = completedInBatch + 1;
  const topLabel = currentBadge.secret ? 'نشان رازآلود کشف شد!' : 'نشان تازه باز شد!';

  return (
    <Dialog
      isOpen
      onOpenChange={(open) => {
        if (!open) acknowledgeCurrent();
      }}
      title={topLabel}
      className="sm:max-w-md"
    >
      <div className="flex flex-col items-center gap-5 pt-1 text-center">
        <Badge variant="accent" className="gap-1.5 px-3.5 py-1.5 text-xs">
          {currentBadge.secret ? (
            <Sparkles className="size-3.5" aria-hidden="true" />
          ) : (
            <Award className="size-3.5" aria-hidden="true" />
          )}
          {topLabel}
        </Badge>

        <div className="relative flex items-center justify-center py-3">
          <span
            aria-hidden="true"
            className="pointer-events-none absolute inset-0 animate-pulse rounded-full bg-accent/25 blur-2xl"
          />
          <span
            aria-hidden="true"
            className="pointer-events-none absolute size-32 rounded-full bg-accent-soft/60 ring-4 ring-accent/15"
          />
          <img
            src={currentBadge.imageUrl}
            alt={currentBadge.title}
            className="motion-unlock relative size-36 object-contain drop-shadow-md"
          />
        </div>

        <div className="flex flex-col items-center gap-1.5">
          <h3 className="text-xl font-black text-ink">{currentBadge.title}</h3>
          <p className="max-w-sm text-sm leading-relaxed text-ink-soft">{currentBadge.description}</p>
        </div>

        {displayTotal > 1 && (
          <span className="text-xs font-bold text-ink-soft">
            {toFaNumber(displayStep)} از {toFaNumber(displayTotal)}
          </span>
        )}

        <Button type="button" variant="accent" block onPress={acknowledgeCurrent}>
          {hasMore ? `نشان بعدی (${toFaNumber(displayStep)} از ${toFaNumber(displayTotal)})` : 'عالیه!'}
        </Button>
      </div>
    </Dialog>
  );
};
