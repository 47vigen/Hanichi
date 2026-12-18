import {useQueryClient} from '@tanstack/react-query';
import {ExternalLink} from 'lucide-react';
import {useMemo, useState} from 'react';

import {getGetAiSettingsQueryKey, usePutAiTierSetting} from '@API/Proxy/endpoints/ai-settings/ai-settings';
import type {AiCatalogProvider, AiProvider, AiTierSetting} from '@API/Proxy/types';
import {PutAiTierSettingBody} from '@API/Proxy/zod/ai-settings/ai-settings.zod';
import {TIER_META} from '@Settings/constants';

import {Button} from '@components/ui/Button';
import {Chip} from '@components/ui/Chip';
import {Dialog} from '@components/ui/Dialog';
import {Select, type SelectOption} from '@components/ui/Select';
import {TextField} from '@components/ui/TextField';

type TierEditDialogProps = {
  setting: AiTierSetting;
  providers: AiCatalogProvider[];
  isOpen: boolean;
  onOpenChange: (isOpen: boolean) => void;
  onSaved?: () => void;
};

type FormErrors = {
  provider?: string;
  model?: string;
  apiKey?: string;
  baseUrl?: string;
  form?: string;
};

const MODEL_PLACEHOLDERS: Partial<Record<AiProvider, string>> = {
  tokenharbor: 'مثلاً claude-sonnet-5.5 یا gpt-6.2-sol',
  anthropic: 'مثلاً claude-sonnet-5-5 یا claude-opus-5-5',
  openai: 'مثلاً gpt-6.1-sol یا gpt-6-astra',
  google: 'مثلاً gemini-2.5-pro یا gemini-2.5-flash',
  openrouter: 'مثلاً anthropic/claude-sonnet-4 یا google/gemini-2.5-pro',
  openai_compatible: 'مثلاً gpt-4.1 یا deepseek-chat یا qwen2.5:14b'
};

const pickDefaultModel = (provider: AiCatalogProvider | undefined, tier: AiTierSetting['tier']): string => {
  if (!provider || provider.models.length === 0) return '';
  const recommended = provider.models.find((m) => m.recommendedTiers.includes(tier));
  return (recommended ?? provider.models[0])?.id ?? '';
};

type TierEditFormProps = {
  setting: AiTierSetting;
  providers: AiCatalogProvider[];
  onClose: () => void;
  onSaved?: () => void;
};

const TierEditForm = ({setting, providers, onClose, onSaved}: TierEditFormProps) => {
  const queryClient = useQueryClient();
  const initialProvider = setting.provider ?? providers[0]?.id ?? 'anthropic';
  const initialProviderObj = providers.find((p) => p.id === initialProvider);

  const [provider, setProvider] = useState<AiProvider>(initialProvider);
  const [model, setModel] = useState<string>(
    setting.model ?? pickDefaultModel(initialProviderObj, setting.tier)
  );
  const [apiKey, setApiKey] = useState<string>('');
  const [baseUrl, setBaseUrl] = useState<string>(setting.baseUrl ?? '');
  const [errors, setErrors] = useState<FormErrors>({});

  const putSetting = usePutAiTierSetting({
    mutation: {
      onSuccess: async () => {
        await queryClient.invalidateQueries({queryKey: getGetAiSettingsQueryKey()});
        onSaved?.();
        onClose();
      }
    }
  });

  const selectedProvider = useMemo(
    () => providers.find((item) => item.id === provider),
    [providers, provider]
  );

  const providerOptions: SelectOption[] = useMemo(
    () => providers.map((item) => ({id: item.id, label: item.name})),
    [providers]
  );

  const suggestedModels = useMemo(() => {
    if (!selectedProvider) return [];
    return [...selectedProvider.models]
      .sort((a, b) => {
        const aRec = a.recommendedTiers.includes(setting.tier) ? 0 : 1;
        const bRec = b.recommendedTiers.includes(setting.tier) ? 0 : 1;
        return aRec - bRec;
      })
      .slice(0, 6);
  }, [selectedProvider, setting.tier]);

  // Mirrors the backend rule: a stored key is reused only while provider and endpoint stay the same
  // (so a key can't be redirected to another server).
  const canKeepExistingKey =
    setting.source === 'user' && setting.provider === provider && baseUrl.trim() === (setting.baseUrl ?? '');

  const handleProviderChange = (nextId: string) => {
    const nextProvider = nextId as AiProvider;
    setProvider(nextProvider);
    setErrors((prev) => ({...prev, provider: undefined, apiKey: undefined, baseUrl: undefined}));

    const prevProviderObj = providers.find((p) => p.id === provider);
    const nextProviderObj = providers.find((p) => p.id === nextProvider);
    const wasCatalogDefault = prevProviderObj?.models.some((m) => m.id === model) ?? false;
    if (
      nextProviderObj &&
      (model.trim() === '' || wasCatalogDefault) &&
      !nextProviderObj.models.some((m) => m.id === model)
    ) {
      setModel(pickDefaultModel(nextProviderObj, setting.tier));
    }
  };

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const nextErrors: FormErrors = {};

    const trimmedModel = model.trim();
    const trimmedKey = apiKey.trim();
    const trimmedBaseUrl = baseUrl.trim();

    if (!trimmedModel) {
      nextErrors.model = 'نام مدل را وارد یا انتخاب کن.';
    }

    if (!canKeepExistingKey && trimmedKey.length === 0) {
      nextErrors.apiKey = 'وارد کردن کلید API الزامی است.';
    } else if (trimmedKey.length > 0 && trimmedKey.length < 8) {
      nextErrors.apiKey = 'کلید API باید حداقل ۸ کاراکتر باشد.';
    }

    if (selectedProvider?.requiresBaseUrl && !trimmedBaseUrl) {
      nextErrors.baseUrl = 'برای این سرویس‌دهنده، آدرس Base URL الزامی است.';
    }

    if (Object.keys(nextErrors).length > 0) {
      setErrors(nextErrors);
      return;
    }

    const payload = {
      provider,
      model: trimmedModel,
      ...(trimmedKey ? {apiKey: trimmedKey} : {}),
      baseUrl: trimmedBaseUrl || null
    };

    const parsed = PutAiTierSettingBody.safeParse(payload);
    if (!parsed.success) {
      setErrors({form: 'لطفاً مقادیر واردشده را دوباره بررسی کن.'});
      return;
    }

    setErrors({});
    putSetting.mutate({tier: setting.tier, data: parsed.data});
  };

  return (
    <form className="flex flex-col gap-4" onSubmit={handleSubmit} noValidate>
      <Select
        label="سرویس‌دهنده"
        options={providerOptions}
        value={provider}
        onChange={handleProviderChange}
        errorMessage={errors.provider}
      />

      <div className="flex flex-col gap-2">
        <TextField
          label="نام مدل"
          ltr
          isRequired
          value={model}
          onChange={(next) => {
            setModel(next);
            setErrors((prev) => ({...prev, model: undefined}));
          }}
          placeholder={MODEL_PLACEHOLDERS[provider] ?? 'مثلاً my-custom-model'}
          errorMessage={errors.model}
        />
        {suggestedModels.length > 0 && (
          <div className="flex flex-wrap items-center gap-1.5">
            <span className="text-[11px] font-semibold text-ink-soft">پیشنهاد سریع:</span>
            {suggestedModels.map((item) => (
              <Chip
                key={item.id}
                variant={model.trim() === item.id ? 'selected' : 'subtle'}
                onPress={() => {
                  setModel(item.id);
                  setErrors((prev) => ({...prev, model: undefined}));
                }}
              >
                <span dir="ltr" className="font-mono text-[11px]">
                  {item.id}
                </span>
              </Chip>
            ))}
          </div>
        )}
        {!errors.model && suggestedModels.length === 0 && (
          <p className="text-xs text-ink-soft">شناسهٔ دقیق مدل دلخواهت رو اینجا وارد کن.</p>
        )}
      </div>

      <div className="flex flex-col gap-1.5">
        <TextField
          label="کلید API"
          type="password"
          ltr
          autoComplete="off"
          value={apiKey}
          onChange={(next) => {
            setApiKey(next);
            setErrors((prev) => ({...prev, apiKey: undefined}));
          }}
          placeholder={canKeepExistingKey ? 'خالی بذار تا کلید فعلی بمونه' : 'sk-...'}
          errorMessage={errors.apiKey}
        />
        {selectedProvider?.keyUrl && (
          <a
            href={selectedProvider.keyUrl}
            target="_blank"
            rel="noreferrer"
            className="inline-flex w-fit items-center gap-1 text-xs font-semibold text-accent hover:underline"
          >
            دریافت کلید از {selectedProvider.name}
            <ExternalLink className="size-3" />
          </a>
        )}
      </div>

      <div className="flex flex-col gap-1.5">
        <TextField
          label={selectedProvider?.requiresBaseUrl ? 'آدرس سرور (Base URL)' : 'آدرس API سفارشی (اختیاری)'}
          type="url"
          ltr
          isRequired={Boolean(selectedProvider?.requiresBaseUrl)}
          value={baseUrl}
          onChange={(next) => {
            setBaseUrl(next);
            setErrors((prev) => ({...prev, baseUrl: undefined}));
          }}
          placeholder={
            selectedProvider?.requiresBaseUrl
              ? 'https://api.example.com/v1'
              : 'خالی = آدرس پیش‌فرض (مثلاً https://proxy.example.com/v1)'
          }
          errorMessage={errors.baseUrl}
        />
        {!errors.baseUrl && (
          <p className="text-xs text-ink-soft">
            {selectedProvider?.requiresBaseUrl
              ? 'آدرس پایهٔ API سازگار با OpenAI (با https یا http://localhost).'
              : 'اگر از پروکسی، ریلی یا سرور اختصاصی استفاده می‌کنی اینجا وارد کن؛ وگرنه خالی بگذار.'}
          </p>
        )}
      </div>

      {(errors.form || putSetting.error) && (
        <p
          role="alert"
          className="rounded-2xl border border-danger/20 bg-red-50 px-4 py-3 text-sm text-danger"
        >
          {errors.form ?? putSetting.error?.message}
        </p>
      )}

      <div className="mt-2 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
        <Button type="button" variant="ghost" onPress={onClose} isDisabled={putSetting.isPending}>
          انصراف
        </Button>
        <Button type="submit" isPending={putSetting.isPending}>
          ذخیره تنظیمات
        </Button>
      </div>
    </form>
  );
};

export const TierEditDialog = ({setting, providers, isOpen, onOpenChange, onSaved}: TierEditDialogProps) => {
  const tierMeta = TIER_META[setting.tier];

  return (
    <Dialog
      isOpen={isOpen}
      onOpenChange={onOpenChange}
      title={`تنظیم مدل ${tierMeta.title}`}
      description={tierMeta.description}
    >
      {isOpen && (
        <TierEditForm
          setting={setting}
          providers={providers}
          onClose={() => onOpenChange(false)}
          onSaved={onSaved}
        />
      )}
    </Dialog>
  );
};
