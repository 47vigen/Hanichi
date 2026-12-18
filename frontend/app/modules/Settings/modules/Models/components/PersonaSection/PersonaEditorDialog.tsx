import {useQueryClient} from '@tanstack/react-query';
import {Plus} from 'lucide-react';
import {type FormEvent, type KeyboardEvent, useState} from 'react';
import {cn} from 'tailwind-variants';

import {
  getListAiPersonasQueryKey,
  useCreateAiPersona,
  useSetActiveAiPersona,
  useUpdateAiPersona
} from '@API/Proxy/endpoints/ai-settings/ai-settings';
import type {AiPersona, AiPersonaInput, AiPersonaTone} from '@API/Proxy/types';

import {Button} from '@components/ui/Button';
import {Chip} from '@components/ui/Chip';
import {Dialog} from '@components/ui/Dialog';
import {Switch} from '@components/ui/Switch';
import {TextField} from '@components/ui/TextField';
import {toFaNumber} from '@utils/number';

import {
  MAX_PERSONA_TRAITS,
  PERSONA_AVATAR_OPTIONS,
  PERSONA_TONE_OPTIONS,
  PERSONA_TRAIT_PRESETS
} from './personaMeta';

export type PersonaEditorDialogProps = {
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  /** When provided, edits this custom persona; otherwise creates a new one. */
  persona?: AiPersona | null;
};

type PersonaEditorFormProps = {
  persona?: AiPersona | null;
  onClose: () => void;
};

const PersonaEditorForm = ({persona, onClose}: PersonaEditorFormProps) => {
  const queryClient = useQueryClient();
  const isEditing = Boolean(persona);

  const [name, setName] = useState(persona?.name ?? '');
  const [tagline, setTagline] = useState(persona?.tagline ?? '');
  const [avatar, setAvatar] = useState(persona?.avatar || 'sparkles');
  const [tone, setTone] = useState<AiPersonaTone>(persona?.tone ?? 'balanced');
  const [traits, setTraits] = useState<string[]>(persona?.traits ?? []);
  const [customTrait, setCustomTrait] = useState('');
  const [instructions, setInstructions] = useState(persona?.instructions ?? '');
  const [activateOnCreate, setActivateOnCreate] = useState(true);
  const [nameError, setNameError] = useState<string | undefined>(undefined);
  const [submitError, setSubmitError] = useState<string | null>(null);

  const createMutation = useCreateAiPersona();
  const updateMutation = useUpdateAiPersona();
  const setActiveMutation = useSetActiveAiPersona();

  const isPending = createMutation.isPending || updateMutation.isPending || setActiveMutation.isPending;

  const customOnlyTraits = traits.filter((item) => !PERSONA_TRAIT_PRESETS.includes(item));
  const canAddMoreTraits = traits.length < MAX_PERSONA_TRAITS;

  const togglePresetTrait = (trait: string) => {
    setTraits((prev) => {
      if (prev.includes(trait)) {
        return prev.filter((item) => item !== trait);
      }
      if (prev.length >= MAX_PERSONA_TRAITS) return prev;
      return [...prev, trait];
    });
  };

  const addCustomTrait = () => {
    const trimmed = customTrait.trim().slice(0, 40);
    if (!trimmed) return;
    if (traits.includes(trimmed) || traits.length >= MAX_PERSONA_TRAITS) {
      setCustomTrait('');
      return;
    }
    setTraits((prev) => [...prev, trimmed]);
    setCustomTrait('');
  };

  const handleCustomTraitKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'Enter') {
      event.preventDefault();
      addCustomTrait();
    }
  };

  const removeTrait = (trait: string) => {
    setTraits((prev) => prev.filter((item) => item !== trait));
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setSubmitError(null);

    const trimmedName = name.trim();
    if (!trimmedName) {
      setNameError('نام کاراکتر را وارد کن.');
      return;
    }
    setNameError(undefined);

    const payload: AiPersonaInput = {
      name: trimmedName,
      tagline: tagline.trim() || undefined,
      avatar,
      tone,
      traits,
      instructions: instructions.trim() || undefined
    };

    try {
      if (persona) {
        const res = await updateMutation.mutateAsync({personaId: persona.id, data: payload});
        if (res.status !== 200) {
          setSubmitError('ذخیره‌ی تغییرات انجام نشد.');
          return;
        }
      } else {
        const res = await createMutation.mutateAsync({data: payload});
        if (res.status !== 201) {
          setSubmitError('ساخت کاراکتر انجام نشد.');
          return;
        }
        if (activateOnCreate) {
          await setActiveMutation.mutateAsync({data: {personaId: res.data.id}});
        }
      }

      await queryClient.invalidateQueries({queryKey: getListAiPersonasQueryKey()});
      onClose();
    } catch (err) {
      setSubmitError(err instanceof Error ? err.message : 'خطایی در ذخیره‌ی مربی رخ داد.');
    }
  };

  return (
    <form
      onSubmit={(e) => void handleSubmit(e)}
      className="flex max-h-[75vh] flex-col gap-5 overflow-y-auto pe-1"
    >
      {submitError && (
        <p
          role="alert"
          className="rounded-2xl border border-danger/20 bg-danger-soft px-4 py-3 text-sm text-danger"
        >
          {submitError}
        </p>
      )}

      <TextField
        label="نام کاراکتر"
        isRequired
        maxLength={60}
        value={name}
        onChange={(val) => {
          setName(val);
          if (nameError) setNameError(undefined);
        }}
        errorMessage={nameError}
        placeholder="مثلاً: استاد بهرام یا مربی پایتون"
      />

      <TextField
        label="توضیح کوتاه"
        maxLength={160}
        value={tagline}
        onChange={setTagline}
        placeholder="یک خط درباره سبک این مربی"
      />

      {/* Avatar picker */}
      <div className="flex flex-col gap-2">
        <span className="text-sm font-semibold text-ink-soft">آیکون</span>
        <div
          role="radiogroup"
          aria-label="انتخاب آیکون مربی"
          className="grid grid-cols-4 gap-2.5 sm:grid-cols-8"
        >
          {PERSONA_AVATAR_OPTIONS.map(({key, label, Icon}) => {
            const isSelected = avatar === key;
            return (
              <button
                key={key}
                type="button"
                role="radio"
                aria-checked={isSelected}
                aria-label={label}
                onClick={() => setAvatar(key)}
                className={cn(
                  'grid h-12 cursor-pointer place-items-center rounded-2xl border-2 transition outline-none focus-visible:ring-4 focus-visible:ring-accent/30',
                  isSelected
                    ? 'border-accent bg-accent-soft text-accent shadow-xs'
                    : 'border-line bg-paper/50 text-ink-soft hover:border-ink/30 hover:text-ink'
                )}
              >
                <Icon className="size-5" aria-hidden="true" />
              </button>
            );
          })}
        </div>
      </div>

      {/* Tone picker */}
      <div className="flex flex-col gap-2">
        <span className="text-sm font-semibold text-ink-soft">لحن صحبت</span>
        <div className="flex flex-wrap gap-2">
          {PERSONA_TONE_OPTIONS.map((opt) => (
            <Chip
              key={opt.value}
              variant={tone === opt.value ? 'selected' : 'subtle'}
              onPress={() => setTone(opt.value)}
            >
              {opt.label}
            </Chip>
          ))}
        </div>
      </div>

      {/* Teaching traits */}
      <div className="flex flex-col gap-2.5">
        <div className="flex items-center justify-between gap-2">
          <span className="text-sm font-semibold text-ink-soft">ویژگی‌های آموزشی</span>
          <span className="text-xs font-semibold text-ink-soft">
            {toFaNumber(traits.length)} از {toFaNumber(MAX_PERSONA_TRAITS)}
          </span>
        </div>

        <div className="flex flex-wrap gap-2">
          {PERSONA_TRAIT_PRESETS.map((preset) => {
            const selected = traits.includes(preset);
            return (
              <Chip
                key={preset}
                variant={selected ? 'selected' : 'subtle'}
                isDisabled={!selected && !canAddMoreTraits}
                onPress={() => togglePresetTrait(preset)}
              >
                {preset}
              </Chip>
            );
          })}
          {customOnlyTraits.map((trait) => (
            <Chip
              key={trait}
              variant="selected"
              onRemove={() => removeTrait(trait)}
              removeLabel={`حذف ${trait}`}
            >
              {trait}
            </Chip>
          ))}
        </div>

        <div className="flex items-center gap-2">
          <input
            type="text"
            value={customTrait}
            onChange={(e) => setCustomTrait(e.target.value)}
            onKeyDown={handleCustomTraitKeyDown}
            maxLength={40}
            disabled={!canAddMoreTraits}
            placeholder={
              canAddMoreTraits
                ? 'ویژگی دلخواه بنویس و Enter بزن...'
                : `حداکثر ${toFaNumber(MAX_PERSONA_TRAITS)} ویژگی می‌توانی انتخاب کنی`
            }
            className="h-10 min-w-0 flex-1 rounded-2xl border-2 border-line bg-surface px-3.5 text-sm text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink disabled:cursor-not-allowed disabled:opacity-50"
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            isDisabled={!canAddMoreTraits || !customTrait.trim()}
            onPress={addCustomTrait}
          >
            <Plus className="size-3.5" />
            افزودن
          </Button>
        </div>
      </div>

      {/* Custom instructions */}
      <div className="flex flex-col gap-2">
        <div className="flex items-center justify-between gap-2">
          <label htmlFor="persona-instructions" className="text-sm font-semibold text-ink-soft">
            دستورالعمل دلخواه
          </label>
          <span className="text-xs text-ink-soft">
            {toFaNumber(instructions.length)} / {toFaNumber(1500)}
          </span>
        </div>
        <textarea
          id="persona-instructions"
          rows={4}
          maxLength={1500}
          value={instructions}
          onChange={(e) => setInstructions(e.target.value)}
          placeholder="مثلاً: همیشه اول یک مثال واقعی بزن، از اصطلاحات انگلیسی در کنار فارسی استفاده کن و آخر هر درس یک چالش کوچک بپرس."
          className="w-full resize-y rounded-2xl border-2 border-line bg-surface px-4 py-3 text-sm leading-relaxed text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-ink"
        />
      </div>

      {!isEditing && (
        <div className="rounded-2xl border border-line bg-paper/60 px-4 py-3">
          <Switch
            isSelected={activateOnCreate}
            onChange={setActivateOnCreate}
            label="همین الان فعالش کن"
            description="پس از ساخت، این کاراکتر به عنوان مربی فعال انتخاب می‌شود."
          />
        </div>
      )}

      <div className="flex flex-col-reverse gap-2 pt-1 sm:flex-row sm:justify-end">
        <Button type="button" variant="ghost" onPress={onClose} isDisabled={isPending}>
          انصراف
        </Button>
        <Button type="submit" variant="primary" isPending={isPending}>
          {isEditing ? 'ذخیره‌ی تغییرات' : 'ساخت کاراکتر'}
        </Button>
      </div>
    </form>
  );
};

export const PersonaEditorDialog = ({isOpen, onOpenChange, persona}: PersonaEditorDialogProps) => {
  const isEditing = Boolean(persona);

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={onOpenChange}
      title={isEditing ? 'ویرایش شخصیت مربی' : 'ساخت کاراکتر تازه'}
      description={
        isEditing
          ? 'لحن، ویژگی‌ها و دستورالعمل مربی شخصی خودت را تغییر بده.'
          : 'مربی هوش مصنوعی دلخواهت را با لحن و سبک آموزشی مخصوص خودت بساز.'
      }
      className="sm:max-w-xl"
    >
      {isOpen && (
        <PersonaEditorForm key={persona?.id ?? 'new'} persona={persona} onClose={() => onOpenChange(false)} />
      )}
    </Dialog>
  );
};
