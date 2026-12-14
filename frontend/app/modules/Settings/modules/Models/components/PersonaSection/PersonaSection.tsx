import {useQueryClient} from '@tanstack/react-query';
import {AlertCircle, Check, Pencil, Plus, RefreshCw, Trash2} from 'lucide-react';
import {useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getListAiPersonasQueryKey,
  useListAiPersonas,
  useSetActiveAiPersona
} from '@API/Proxy/endpoints/ai-settings/ai-settings';
import type {AiPersona} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';

import {DeletePersonaDialog} from './DeletePersonaDialog';
import {PersonaEditorDialog} from './PersonaEditorDialog';
import {getPersonaAvatarIcon, PERSONA_TONE_LABELS} from './personaMeta';

export const PersonaSection = () => {
  const queryClient = useQueryClient();
  const personasQuery = useListAiPersonas();

  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const [editingPersona, setEditingPersona] = useState<AiPersona | null>(null);
  const [deletingPersona, setDeletingPersona] = useState<AiPersona | null>(null);
  const [selectingId, setSelectingId] = useState<string | null>(null);

  const setActiveMutation = useSetActiveAiPersona({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 200) {
          queryClient.setQueryData(getListAiPersonasQueryKey(), res);
        }
      },
      onSettled: () => {
        setSelectingId(null);
        void queryClient.invalidateQueries({queryKey: getListAiPersonasQueryKey()});
      }
    }
  });

  const data = personasQuery.data?.status === 200 ? personasQuery.data.data : undefined;
  const personas = data?.personas ?? [];
  const activePersonaId = data?.activePersonaId ?? '';

  const handleSelectPersona = (personaId: string) => {
    if (personaId === activePersonaId || setActiveMutation.isPending) return;
    setSelectingId(personaId);
    setActiveMutation.mutate({data: {personaId}});
  };

  return (
    <section className="flex flex-col gap-5">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex flex-col gap-1">
          <h2 className="text-lg font-black text-ink">شخصیت مربی هوش مصنوعی</h2>
          <p className="max-w-prose text-sm text-ink-soft">
            مربی‌ای انتخاب کن که لحن و سبک آموزشش به تو می‌خورد — یا مربی شخصی خودت را بساز.
          </p>
        </div>

        <Button type="button" variant="primary" size="sm" onPress={() => setIsCreateOpen(true)}>
          <Plus className="size-4" />
          ساخت کاراکتر تازه
        </Button>
      </div>

      {setActiveMutation.error && (
        <p
          role="alert"
          className="rounded-2xl border border-danger/20 bg-danger-soft px-4 py-3 text-sm text-danger"
        >
          {setActiveMutation.error.message}
        </p>
      )}

      {personasQuery.isPending && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({length: 6}).map((_, index) => (
            <Card key={index} className="h-48 animate-pulse bg-surface/70" />
          ))}
        </div>
      )}

      {!personasQuery.isPending && personasQuery.error && (
        <Card className="flex flex-col items-start gap-4 p-6">
          <div className="flex items-center gap-2 text-danger">
            <AlertCircle className="size-5 shrink-0" />
            <h3 className="font-bold">دریافت فهرست مربی‌ها انجام نشد</h3>
          </div>
          <p className="text-sm text-ink-soft">{personasQuery.error.message}</p>
          <Button type="button" variant="outline" size="sm" onPress={() => void personasQuery.refetch()}>
            <RefreshCw className="size-3.5" />
            تلاش دوباره
          </Button>
        </Card>
      )}

      {!personasQuery.isPending && !personasQuery.error && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {personas.map((persona) => {
            const isActive = persona.id === activePersonaId;
            const isSelectingThis = selectingId === persona.id && setActiveMutation.isPending;
            const AvatarIcon = getPersonaAvatarIcon(persona.avatar);
            const toneLabel = PERSONA_TONE_LABELS[persona.tone] ?? persona.tone;

            return (
              <Card
                key={persona.id}
                onClick={() => handleSelectPersona(persona.id)}
                className={cn(
                  'group relative flex h-full cursor-pointer flex-col gap-4 p-5 transition',
                  isActive
                    ? 'border-accent/60 bg-gradient-to-b from-accent-soft/25 via-surface to-surface ring-1 ring-accent/25'
                    : 'hover:border-ink/25 hover:bg-surface/95'
                )}
              >
                <div className="flex items-start justify-between gap-3">
                  <div className="flex min-w-0 items-center gap-3">
                    <span
                      className={cn(
                        'grid size-11 shrink-0 place-items-center rounded-2xl transition',
                        isActive
                          ? 'bg-accent-soft text-accent'
                          : 'bg-paper text-ink-soft group-hover:text-ink'
                      )}
                    >
                      <AvatarIcon className="size-5" aria-hidden="true" />
                    </span>

                    <div className="flex min-w-0 flex-col gap-1">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <h3 className="truncate text-base font-black text-ink">
                          <BidiText>{persona.name}</BidiText>
                        </h3>
                        {isActive && <Badge variant="accent">فعال</Badge>}
                        {!persona.builtIn && <Badge variant="neutral">شخصی</Badge>}
                      </div>
                      <span className="w-fit rounded-full bg-paper px-2.5 py-0.5 text-[11px] font-bold text-ink-soft">
                        {toneLabel}
                      </span>
                    </div>
                  </div>

                  {!persona.builtIn && (
                    <div
                      className="flex shrink-0 items-center gap-1"
                      onClick={(event) => event.stopPropagation()}
                    >
                      <button
                        type="button"
                        aria-label={`ویرایش ${persona.name}`}
                        onClick={() => setEditingPersona(persona)}
                        className="grid size-8 cursor-pointer place-items-center rounded-full text-ink-soft transition outline-none hover:bg-ink/5 hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40"
                      >
                        <Pencil className="size-3.5" />
                      </button>
                      <button
                        type="button"
                        aria-label={`حذف ${persona.name}`}
                        onClick={() => setDeletingPersona(persona)}
                        className="grid size-8 cursor-pointer place-items-center rounded-full text-ink-soft transition outline-none hover:bg-danger-soft hover:text-danger focus-visible:ring-2 focus-visible:ring-danger/40"
                      >
                        <Trash2 className="size-3.5" />
                      </button>
                    </div>
                  )}
                </div>

                {persona.tagline && (
                  <p className="text-sm leading-relaxed text-ink-soft">
                    <BidiText>{persona.tagline}</BidiText>
                  </p>
                )}

                {persona.traits.length > 0 && (
                  <div className="flex flex-wrap gap-1.5">
                    {persona.traits.map((trait) => (
                      <span
                        key={trait}
                        className="rounded-full border border-line bg-paper/70 px-2.5 py-0.5 text-xs font-semibold text-ink-soft"
                      >
                        <BidiText>{trait}</BidiText>
                      </span>
                    ))}
                  </div>
                )}

                <div
                  className="mt-auto flex items-center justify-end pt-1"
                  onClick={(event) => event.stopPropagation()}
                >
                  {isActive ? (
                    <span className="inline-flex items-center gap-1.5 text-xs font-bold text-accent">
                      <Check className="size-3.5" />
                      مربی فعال
                    </span>
                  ) : (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      isPending={isSelectingThis}
                      isDisabled={setActiveMutation.isPending && !isSelectingThis}
                      onPress={() => handleSelectPersona(persona.id)}
                    >
                      انتخاب
                    </Button>
                  )}
                </div>
              </Card>
            );
          })}
        </div>
      )}

      <PersonaEditorDialog
        isOpen={isCreateOpen || Boolean(editingPersona)}
        onOpenChange={(open) => {
          if (!open) {
            setIsCreateOpen(false);
            setEditingPersona(null);
          }
        }}
        persona={editingPersona}
      />

      <DeletePersonaDialog persona={deletingPersona} onClose={() => setDeletingPersona(null)} />
    </section>
  );
};
