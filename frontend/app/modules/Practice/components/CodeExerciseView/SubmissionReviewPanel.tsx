import {CheckCircle2, ChevronDown, Clock, Code2, History, Loader2, Sparkles, XCircle} from 'lucide-react';
import {Disclosure, DisclosurePanel, Button as AriaButton} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import type {CodeSubmission} from '@API/Proxy/types';
import {AiErrorBanner} from '@Practice/components/AiErrorBanner';
import {CODE_EXERCISE_COPY} from '@Practice/constants';
import {MarkdownContent} from '@Reader/components/MarkdownContent';
import {McpAwaitingNotice} from '@Settings/modules/Mcp/components/McpAwaitingNotice';

import {Badge} from '@components/ui/Badge';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';
import {formatRelativeTimeFa} from '@utils/date';
import {toFaNumber} from '@utils/number';

export type SubmissionReviewPanelProps = {
  activeSubmission: CodeSubmission | null;
  submissions: CodeSubmission[];
  onSelectSubmission: (submission: CodeSubmission) => void;
  onLoadCode: (code: string) => void;
};

function scoreTone(score: number): 'accent' | 'ink' | 'danger' {
  if (score >= 0.75) return 'accent';
  if (score >= 0.45) return 'ink';
  return 'danger';
}

function scoreBadgeVariant(score: number): 'success' | 'accent' | 'danger' {
  if (score >= 0.75) return 'success';
  if (score >= 0.45) return 'accent';
  return 'danger';
}

/** Shows the active submission's AI review (with pending state and score meter) plus attempt history. */
export const SubmissionReviewPanel = ({
  activeSubmission,
  submissions,
  onSelectSubmission,
  onLoadCode
}: SubmissionReviewPanelProps) => {
  if (!activeSubmission && submissions.length === 0) return null;

  return (
    <div className="flex flex-col gap-4">
      {activeSubmission && (
        <Card className="flex flex-col gap-4 p-5 sm:p-6">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <Sparkles className="size-4 text-accent" />
              <h3 className="text-sm font-bold text-ink">{CODE_EXERCISE_COPY.reviewTitle}</h3>
            </div>
            <span className="inline-flex items-center gap-1 text-xs text-ink-soft">
              <Clock className="size-3.5" />
              {formatRelativeTimeFa(activeSubmission.createdAt)}
            </span>
          </div>

          {activeSubmission.status === 'pending' && (
            <div
              aria-live="polite"
              className="flex flex-col gap-3 rounded-2xl border border-accent/25 bg-accent-soft/30 p-4"
            >
              <div className="flex items-center gap-2.5 text-sm font-bold text-ink">
                <Loader2 className="size-4 shrink-0 animate-spin text-accent" />
                <span>{CODE_EXERCISE_COPY.reviewPendingTitle}</span>
              </div>
              <p className="text-xs leading-relaxed text-ink-soft">
                {CODE_EXERCISE_COPY.reviewPendingSubtitle}
              </p>
              <ProgressBar
                aria-label={CODE_EXERCISE_COPY.reviewPendingTitle}
                isIndeterminate
                size="xs"
                tone="accent"
              />
              <McpAwaitingNotice compact taskLabel="بررسی کد" />
            </div>
          )}

          {activeSubmission.status === 'failed' && (
            <AiErrorBanner message={activeSubmission.error ?? CODE_EXERCISE_COPY.reviewFailedTitle} />
          )}

          {activeSubmission.status === 'ready' && (
            <div className="flex flex-col gap-4">
              {typeof activeSubmission.score === 'number' && (
                <div className="flex flex-col gap-2 rounded-2xl border border-line bg-paper/70 p-4">
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-xs font-bold text-ink-soft">{CODE_EXERCISE_COPY.scoreLabel}</span>
                    <Badge variant={scoreBadgeVariant(activeSubmission.score)}>
                      {toFaNumber(Math.round(activeSubmission.score * 100))}٪
                    </Badge>
                  </div>
                  <ProgressBar
                    aria-label={CODE_EXERCISE_COPY.scoreLabel}
                    value={Math.round(activeSubmission.score * 100)}
                    minValue={0}
                    maxValue={100}
                    size="sm"
                    tone={scoreTone(activeSubmission.score)}
                  />
                </div>
              )}

              {activeSubmission.review && (
                <div className="[&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
                  <MarkdownContent content={activeSubmission.review} readerMode />
                </div>
              )}
            </div>
          )}
        </Card>
      )}

      {submissions.length > 0 && (
        <Disclosure className="overflow-hidden rounded-2xl border border-line bg-surface">
          {({isExpanded}) => (
            <>
              <AriaButton
                slot="trigger"
                className="flex w-full cursor-pointer items-center justify-between gap-3 px-5 py-3.5 text-start transition outline-none hover:bg-paper/60 focus-visible:ring-4 focus-visible:ring-inset focus-visible:ring-accent/30"
              >
                <span className="inline-flex items-center gap-2 text-xs font-bold text-ink">
                  <History className="size-4 text-ink-soft" />
                  <span>{CODE_EXERCISE_COPY.submissionsTitle}</span>
                  <span className="text-ink-soft">({toFaNumber(submissions.length)})</span>
                </span>
                <ChevronDown
                  className={cn(
                    'size-4 text-ink-soft transition-transform duration-200',
                    isExpanded && 'rotate-180'
                  )}
                />
              </AriaButton>

              <DisclosurePanel className="border-t border-line">
                <ul className="divide-y divide-line/70">
                  {submissions.map((sub, idx) => {
                    const attemptNumber = submissions.length - idx;
                    const isSelected = activeSubmission?.id === sub.id;
                    const allPassed = !sub.run.error && sub.run.total > 0 && sub.run.passed === sub.run.total;
                    return (
                      <li
                        key={sub.id}
                        className={cn(
                          'flex flex-wrap items-center justify-between gap-3 px-5 py-3 transition',
                          isSelected && 'bg-accent-soft/25'
                        )}
                      >
                        <button
                          type="button"
                          onClick={() => onSelectSubmission(sub)}
                          className="flex min-w-0 flex-1 cursor-pointer flex-wrap items-center gap-2.5 text-start outline-none"
                        >
                          <span className="text-xs font-bold text-ink">
                            {CODE_EXERCISE_COPY.submissionAttemptPrefix} {toFaNumber(attemptNumber)}
                          </span>

                          {sub.run.total > 0 && (
                            <span
                              className={cn(
                                'inline-flex items-center gap-1 text-xs font-semibold',
                                allPassed ? 'text-success' : 'text-ink-soft'
                              )}
                            >
                              {allPassed ? (
                                <CheckCircle2 className="size-3.5" />
                              ) : (
                                <XCircle className="size-3.5 text-danger" />
                              )}
                              {toFaNumber(sub.run.passed)}/{toFaNumber(sub.run.total)}
                            </span>
                          )}

                          {sub.status === 'pending' && (
                            <Badge variant="accent">
                              <Loader2 className="size-3 animate-spin" />
                              در حال بررسی
                            </Badge>
                          )}

                          {sub.status === 'ready' && typeof sub.score === 'number' && (
                            <Badge variant={scoreBadgeVariant(sub.score)}>
                              {toFaNumber(Math.round(sub.score * 100))}٪
                            </Badge>
                          )}

                          {sub.status === 'failed' && <Badge variant="danger">ناموفق</Badge>}

                          <span className="text-xs text-ink-soft">{formatRelativeTimeFa(sub.createdAt)}</span>
                        </button>

                        <Button
                          type="button"
                          variant="ghost"
                          size="sm"
                          onPress={() => onLoadCode(sub.code)}
                          className="h-8 px-3 text-xs"
                        >
                          <Code2 className="size-3.5" />
                          {CODE_EXERCISE_COPY.loadIntoEditor}
                        </Button>
                      </li>
                    );
                  })}
                </ul>
              </DisclosurePanel>
            </>
          )}
        </Disclosure>
      )}
    </div>
  );
};
