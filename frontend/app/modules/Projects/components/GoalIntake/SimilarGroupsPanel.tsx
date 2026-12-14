import {Users, X} from 'lucide-react';

import type {GroupCard, SimilarGroup} from '@API/Proxy/types';
import {SimilarGroupCard} from '@Groups/components';

import {Button} from '@components/ui/Button';

export type SimilarGroupsPanelProps = {
  groups: SimilarGroup[];
  isDisabled?: boolean;
  onDismiss: () => void;
  onRequestJoin: (group: GroupCard) => void;
};

export const SimilarGroupsPanel = ({
  groups,
  isDisabled = false,
  onDismiss,
  onRequestJoin
}: SimilarGroupsPanelProps) => {
  if (groups.length === 0) return null;

  return (
    <section
      aria-label="گروه‌هایی شبیه به هدفت هست"
      className="animate-panel-in flex flex-col gap-3 rounded-2xl border border-accent/25 bg-accent-soft/20 p-4"
    >
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div className="flex items-start gap-2.5">
          <span className="mt-0.5 grid size-8 shrink-0 place-items-center rounded-xl bg-accent-soft text-accent">
            <Users className="size-4" aria-hidden="true" />
          </span>
          <div className="flex flex-col gap-0.5">
            <h3 className="text-sm font-black text-ink">گروه‌هایی شبیه به هدفت هست</h3>
            <p className="text-xs leading-relaxed text-ink-soft">
              می‌تونی به‌جای ساختن از صفر، از این‌ها استفاده کنی.
            </p>
          </div>
        </div>

        <Button
          type="button"
          variant="ghost"
          size="sm"
          isDisabled={isDisabled}
          onPress={onDismiss}
          className="h-8 px-2.5 text-xs text-ink-soft hover:text-ink"
        >
          <X className="size-3.5" aria-hidden="true" />
          نه، خودم می‌سازم
        </Button>
      </div>

      <div className="flex flex-col gap-2">
        {groups.slice(0, 3).map((similar) => (
          <SimilarGroupCard
            key={similar.group.id}
            similar={similar}
            isDisabled={isDisabled}
            onRequestJoin={onRequestJoin}
          />
        ))}
      </div>
    </section>
  );
};
