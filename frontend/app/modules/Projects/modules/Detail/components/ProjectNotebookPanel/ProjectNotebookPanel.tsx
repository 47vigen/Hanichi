import {Link} from '@tanstack/react-router';
import {
  AlertTriangle,
  Bookmark,
  BookOpenText,
  ChevronDown,
  FileText,
  GraduationCap,
  StickyNote
} from 'lucide-react';
import {useMemo} from 'react';
import {Button as AriaButton, Disclosure, DisclosurePanel} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {useListProjectAnnotations} from '@API/Proxy/endpoints/reader/reader';
import type {ProjectAnnotation} from '@API/Proxy/types';
import {ANNOTATION_KIND_META} from '@Reader/constants';
import {HIGHLIGHT_DOT_COLORS} from '@Reader/utils/themes';

import {BidiText} from '@components/ui/BidiText';
import {toFaNumber} from '@utils/number';

export type ProjectNotebookPanelProps = {
  projectId: string;
};

type NotebookGroup =
  | {
      key: string;
      kind: 'document';
      documentId: string;
      title: string;
      items: ProjectAnnotation[];
    }
  | {
      key: string;
      kind: 'lesson';
      taskId: string;
      title: string;
      items: ProjectAnnotation[];
    };

/**
 * Quiet collapsed-by-default notebook disclosure for a project, grouping
 * highlights, notes, weak and reread marks by document or lesson with deep links.
 */
export const ProjectNotebookPanel = ({projectId}: ProjectNotebookPanelProps) => {
  const query = useListProjectAnnotations(projectId);
  const rawAnnotations = query.data?.status === 200 ? query.data.data : undefined;
  const annotationsCount = rawAnnotations?.length ?? 0;

  const groups = useMemo<NotebookGroup[]>(() => {
    if (!rawAnnotations) return [];
    const map = new Map<string, NotebookGroup>();
    for (const ann of rawAnnotations) {
      if (ann.taskId) {
        const key = `lesson:${ann.taskId}`;
        let group = map.get(key);
        if (!group) {
          group = {
            key,
            kind: 'lesson',
            taskId: ann.taskId,
            title: ann.taskTitle ?? 'درس',
            items: []
          };
          map.set(key, group);
        }
        group.items.push(ann);
      } else if (ann.documentId) {
        const key = `document:${ann.documentId}`;
        let group = map.get(key);
        if (!group) {
          group = {
            key,
            kind: 'document',
            documentId: ann.documentId,
            title: ann.documentTitle ?? 'سند',
            items: []
          };
          map.set(key, group);
        }
        group.items.push(ann);
      }
    }
    return Array.from(map.values());
  }, [rawAnnotations]);

  return (
    <section aria-label="دفترچه پروژه" className="min-w-0">
      <Disclosure className="rounded-card border border-line bg-surface/80">
        {({isExpanded}) => (
          <>
            <AriaButton
              slot="trigger"
              className="flex w-full cursor-pointer items-center justify-between gap-3 px-5 py-4 text-start transition outline-none hover:bg-paper/60 focus-visible:ring-4 focus-visible:ring-inset focus-visible:ring-accent/30"
            >
              <div className="flex items-center gap-2">
                <BookOpenText className="size-4 text-ink-soft" />
                <h2 className="text-sm font-bold text-ink">
                  دفترچه{' '}
                  {!query.isPending && (
                    <span className="font-semibold text-ink-soft">({toFaNumber(annotationsCount)})</span>
                  )}
                </h2>
              </div>
              <ChevronDown
                className={cn(
                  'size-4 text-ink-soft transition-transform duration-200',
                  isExpanded && 'rotate-180'
                )}
              />
            </AriaButton>

            <DisclosurePanel className="border-t border-line px-5 py-4">
              {query.isPending ? (
                <div className="flex flex-col gap-2.5">
                  <div className="h-4 w-1/2 animate-pulse rounded-full bg-line/60" />
                  <div className="h-14 w-full animate-pulse rounded-xl bg-line/40" />
                </div>
              ) : groups.length === 0 ? (
                <p className="text-xs leading-relaxed text-ink-soft">
                  هنوز یادداشت یا هایلایتی در این پروژه ثبت نکرده‌ای. هنگام خواندن هر سند یا درس، بخشی از متن را
                  انتخاب کن.
                </p>
              ) : (
                <div className="flex flex-col gap-4">
                  {groups.map((group) => (
                    <div key={group.key} className="flex flex-col gap-2">
                      {group.kind === 'lesson' ? (
                        <Link
                          to="/tasks/$taskId"
                          params={{taskId: group.taskId}}
                          className="inline-flex min-w-0 items-center gap-1.5 text-xs font-bold text-ink transition hover:text-accent"
                        >
                          <GraduationCap className="size-3.5 shrink-0 text-accent" aria-hidden="true" />
                          <span className="sr-only">درس: </span>
                          <span className="truncate">
                            <BidiText>{group.title}</BidiText>
                          </span>
                        </Link>
                      ) : (
                        <Link
                          to="/projects/$projectId/documents/$documentId"
                          params={{projectId, documentId: group.documentId}}
                          className="inline-flex min-w-0 items-center gap-1.5 text-xs font-bold text-ink transition hover:text-accent"
                        >
                          <FileText className="size-3.5 shrink-0 text-ink-soft" aria-hidden="true" />
                          <span className="sr-only">سند: </span>
                          <span className="truncate">
                            <BidiText>{group.title}</BidiText>
                          </span>
                        </Link>
                      )}

                      <ul className="flex flex-col gap-2">
                        {group.items.map((ann) => {
                          const dotColor = ann.color
                            ? HIGHLIGHT_DOT_COLORS[ann.color]
                            : HIGHLIGHT_DOT_COLORS.yellow;
                          const kindLabel = ANNOTATION_KIND_META[ann.kind].label || ann.kind;

                          const isFreeNote = ann.selector === null;

                          const cardBody = (
                            <>
                              <div className="flex flex-wrap items-center gap-1.5 text-[11px] font-bold text-ink-soft">
                                {ann.kind === 'highlight' && (
                                  <span
                                    className="size-2 shrink-0 rounded-full"
                                    style={{backgroundColor: dotColor}}
                                  />
                                )}
                                {ann.kind === 'note' && <StickyNote className="size-3 text-amber-500" />}
                                {ann.kind === 'weak' && <AlertTriangle className="size-3 text-rose-500" />}
                                {ann.kind === 'reread' && <Bookmark className="size-3 text-sky-500" />}
                                <span>{isFreeNote ? 'یادداشت آزاد' : kindLabel}</span>
                                {ann.translationLang && (
                                  <span className="rounded-full bg-accent-soft px-1.5 py-0.5 text-[10px] font-bold text-accent">
                                    ترجمه
                                  </span>
                                )}
                              </div>

                              {ann.selector && (
                                <p className="line-clamp-2 text-xs leading-relaxed text-ink-soft">
                                  <BidiText>{ann.selector.exact}</BidiText>
                                </p>
                              )}

                              {ann.body && (
                                <p className="line-clamp-2 text-xs font-medium text-ink">
                                  <BidiText>{ann.body}</BidiText>
                                </p>
                              )}
                            </>
                          );

                          const cardClassName =
                            'flex flex-col gap-1.5 rounded-xl border border-line/80 bg-paper/50 p-3 transition outline-none hover:border-ink/30 focus-visible:ring-4 focus-visible:ring-accent/30';

                          return (
                            <li key={ann.id}>
                              {group.kind === 'lesson' ? (
                                <Link
                                  to="/tasks/$taskId"
                                  params={{taskId: group.taskId}}
                                  search={{annotationId: ann.id}}
                                  className={cardClassName}
                                >
                                  {cardBody}
                                </Link>
                              ) : (
                                <Link
                                  to="/projects/$projectId/documents/$documentId"
                                  params={{projectId, documentId: group.documentId}}
                                  search={{annotationId: ann.id}}
                                  className={cardClassName}
                                >
                                  {cardBody}
                                </Link>
                              )}
                            </li>
                          );
                        })}
                      </ul>
                    </div>
                  ))}
                </div>
              )}
            </DisclosurePanel>
          </>
        )}
      </Disclosure>
    </section>
  );
};
