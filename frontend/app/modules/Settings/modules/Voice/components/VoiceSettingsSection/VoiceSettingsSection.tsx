import {useQueryClient} from '@tanstack/react-query';
import {
  AlertCircle,
  Check,
  CheckCircle2,
  Headphones,
  KeyRound,
  Loader2,
  Minus,
  Play,
  Plus,
  RefreshCw,
  Square,
  Volume2
} from 'lucide-react';
import {useEffect, useMemo, useRef, useState} from 'react';
import {
  Button as AriaButton,
  Radio,
  RadioGroup,
  Slider,
  SliderThumb,
  SliderTrack
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {
  getGetVoiceSampleUrl,
  getGetVoiceSettingsQueryKey,
  useGetVoiceSettings,
  useTestVoice,
  useUpdateVoiceSettings
} from '@API/Proxy/endpoints/podcast/podcast';
import type {VoiceProvider, VoiceSettings, VoiceTestResult} from '@API/Proxy/types';
import {
  UpdateVoiceSettingsBody,
  updateVoiceSettingsBodySpeedMax,
  updateVoiceSettingsBodySpeedMin
} from '@API/Proxy/zod/podcast/podcast.zod';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Select, type SelectOption} from '@components/ui/Select';
import {TextField} from '@components/ui/TextField';
import {claimAudioPlayback, releaseAudioPlayback} from '@libs/Audio';
import {toFaNumber} from '@utils/number';

const SPEED_STEP = 0.05;
const DEFAULT_SPEED = 1;

const PROVIDER_CARDS: {
  id: VoiceProvider;
  title: string;
  description: string;
  badge?: string;
}[] = [
  {
    id: 'piper',
    title: 'Piper — رایگان و روی سرور خودت',
    description: 'صداهای فارسی محلی بدون نیاز به کلید API یا هزینه‌ی اضافه.',
    badge: 'پیشنهادی'
  },
  {
    id: 'openai_compatible',
    title: 'سرویس سازگار با OpenAI',
    description: 'اتصال به هر سرویس تبدیل متن به گفتار با API سازگار با OpenAI (مثل /v1/audio/speech).'
  }
];

function VoiceSampleButton({voice, disabled}: {voice: string; disabled?: boolean}) {
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const [state, setState] = useState<'idle' | 'loading' | 'playing' | 'error'>('idle');
  const sampleUrl = voice ? getGetVoiceSampleUrl({voice}) : '';

  useEffect(() => {
    const audio = audioRef.current;
    return () => {
      if (audio) {
        audio.pause();
        releaseAudioPlayback(audio);
      }
    };
  }, []);

  const handleToggle = () => {
    const audio = audioRef.current;
    if (!audio || !sampleUrl) return;

    if (state === 'playing' || state === 'loading') {
      audio.pause();
      audio.currentTime = 0;
      releaseAudioPlayback(audio);
      setState('idle');
      return;
    }

    setState('loading');
    audio.currentTime = 0;
    claimAudioPlayback(audio);
    void audio.play().catch(() => {
      releaseAudioPlayback(audio);
      setState('error');
    });
  };

  return (
    <div className="flex shrink-0 items-center">
      <audio
        ref={audioRef}
        src={sampleUrl || undefined}
        preload="none"
        onPlay={() => {
          if (audioRef.current) claimAudioPlayback(audioRef.current);
          setState('playing');
        }}
        onPause={() => {
          if (audioRef.current) releaseAudioPlayback(audioRef.current);
          setState((prev) => (prev === 'error' ? prev : 'idle'));
        }}
        onEnded={() => {
          if (audioRef.current) releaseAudioPlayback(audioRef.current);
          setState('idle');
        }}
        onError={() => {
          if (audioRef.current) releaseAudioPlayback(audioRef.current);
          setState('error');
        }}
      />
      <Button
        type="button"
        variant={state === 'playing' ? 'accent' : 'outline'}
        size="sm"
        isDisabled={disabled || !voice}
        onPress={handleToggle}
        aria-label={state === 'playing' ? 'توقف نمونه‌ی صدا' : 'پخش نمونه‌ی صدا'}
        className="h-12 shrink-0 px-4"
      >
        {state === 'loading' ? (
          <Loader2 className="size-4 animate-spin" />
        ) : state === 'playing' ? (
          <Square className="size-3.5 fill-current" />
        ) : (
          <Play className="size-4 fill-current" />
        )}
        <span>{state === 'playing' ? 'توقف' : state === 'error' ? 'خطا' : 'نمونه'}</span>
      </Button>
    </div>
  );
}

type TestFeedback = {kind: 'result'; result: VoiceTestResult} | {kind: 'error'; message: string};

function VoiceSettingsForm({settings}: {settings: VoiceSettings}) {
  const queryClient = useQueryClient();

  const [provider, setProvider] = useState<VoiceProvider>(settings.provider ?? 'piper');
  const [hostVoice, setHostVoice] = useState<string>(settings.hostVoice);
  const [guestVoice, setGuestVoice] = useState<string>(settings.guestVoice);
  const [speed, setSpeed] = useState<number>(settings.speed ?? DEFAULT_SPEED);
  const [baseUrl, setBaseUrl] = useState<string>(settings.baseUrl ?? '');
  const [model, setModel] = useState<string>(settings.model ?? '');
  const [apiKey, setApiKey] = useState<string>('');
  const [formError, setFormError] = useState<string | null>(null);
  const [savedBanner, setSavedBanner] = useState(false);
  const [testFeedback, setTestFeedback] = useState<TestFeedback | null>(null);

  const voicesForProvider = useMemo(
    () => settings.voices.filter((item) => item.provider === provider),
    [settings.voices, provider]
  );

  const voiceOptions: SelectOption[] = useMemo(
    () => voicesForProvider.map((item) => ({id: item.id, label: item.label})),
    [voicesForProvider]
  );

  const updateMutation = useUpdateVoiceSettings({
    mutation: {
      onSuccess: async (res) => {
        if (res.status === 200) {
          queryClient.setQueryData(getGetVoiceSettingsQueryKey(), res);
          setApiKey('');
          setSavedBanner(true);
          setFormError(null);
          setTestFeedback(null);
        }
        await queryClient.invalidateQueries({queryKey: getGetVoiceSettingsQueryKey()});
      },
      onError: (err) => {
        setSavedBanner(false);
        setFormError(err.message || 'ذخیره‌ی تنظیمات صدا انجام نشد.');
      }
    }
  });

  const testMutation = useTestVoice({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 200) {
          setTestFeedback({kind: 'result', result: res.data});
        }
      },
      onError: (err) => {
        setTestFeedback({kind: 'error', message: err.message || 'تست صدا با خطا روبه‌رو شد.'});
      },
      onSettled: () => {
        void queryClient.invalidateQueries({queryKey: getGetVoiceSettingsQueryKey()});
      }
    }
  });

  const handleProviderChange = (nextValue: string) => {
    const nextProvider = nextValue as VoiceProvider;
    setProvider(nextProvider);
    setSavedBanner(false);
    setFormError(null);

    const nextVoices = settings.voices.filter((item) => item.provider === nextProvider);
    if (nextVoices.length > 0) {
      if (!nextVoices.some((v) => v.id === hostVoice)) {
        setHostVoice(nextVoices[0]?.id ?? '');
      }
      if (!nextVoices.some((v) => v.id === guestVoice)) {
        setGuestVoice((nextVoices[1] ?? nextVoices[0])?.id ?? '');
      }
    }
  };

  const clampSpeed = (val: number) => {
    const clamped = Math.min(updateVoiceSettingsBodySpeedMax, Math.max(updateVoiceSettingsBodySpeedMin, val));
    return Math.round(clamped * 100) / 100;
  };

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setFormError(null);
    setSavedBanner(false);

    const trimmedHost = hostVoice.trim();
    const trimmedGuest = guestVoice.trim();
    if (!trimmedHost || !trimmedGuest) {
      setFormError('صدای میزبان و مهمان را انتخاب کن.');
      return;
    }

    const trimmedBaseUrl = baseUrl.trim();
    const trimmedModel = model.trim();
    const trimmedKey = apiKey.trim();

    if (provider === 'openai_compatible' && !trimmedBaseUrl) {
      setFormError('برای سرویس سازگار با OpenAI، آدرس سرور (Base URL) را وارد کن.');
      return;
    }

    const payload = {
      provider,
      hostVoice: trimmedHost,
      guestVoice: trimmedGuest,
      speed: clampSpeed(speed),
      ...(provider === 'openai_compatible'
        ? {
            baseUrl: trimmedBaseUrl || null,
            model: trimmedModel || null,
            ...(trimmedKey ? {apiKey: trimmedKey} : {})
          }
        : {
            baseUrl: null,
            model: null
          })
    };

    const parsed = UpdateVoiceSettingsBody.safeParse(payload);
    if (!parsed.success) {
      setFormError('مقادیر واردشده معتبر نیستند. لطفاً دوباره بررسی کن.');
      return;
    }

    updateMutation.mutate({data: parsed.data});
  };

  const isDirty =
    provider !== settings.provider ||
    hostVoice !== settings.hostVoice ||
    guestVoice !== settings.guestVoice ||
    Math.abs(speed - (settings.speed ?? DEFAULT_SPEED)) > 0.001 ||
    (provider === 'openai_compatible' &&
      (baseUrl.trim() !== (settings.baseUrl ?? '') ||
        model.trim() !== (settings.model ?? '') ||
        apiKey.trim().length > 0));

  return (
    <form onSubmit={handleSubmit} noValidate className="flex flex-col gap-6">
      <Card className="flex flex-col gap-6 p-6 sm:p-7">
        {/* Header + Availability badge */}
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="flex items-start gap-3">
            <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
              <Headphones className="size-5" aria-hidden="true" />
            </span>
            <div>
              <h2 className="text-lg font-black text-ink">صدا و پادکست</h2>
              <p className="mt-0.5 max-w-prose text-sm text-ink-soft">
                سرویس تبدیل متن به گفتار، صدای میزبان و مهمان و سرعت خوانش پادکست‌های هر قدم را اینجا تنظیم کن.
              </p>
            </div>
          </div>

          <Badge variant={settings.available ? 'success' : 'danger'}>
            {settings.available ? (
              <>
                <CheckCircle2 className="size-3.5" aria-hidden="true" />
                سرویس صدا آماده است
              </>
            ) : (
              <>
                <AlertCircle className="size-3.5" aria-hidden="true" />
                سرویس صدا در دسترس نیست
              </>
            )}
          </Badge>
        </div>

        {/* Provider selection */}
        <RadioGroup
          value={provider}
          onChange={handleProviderChange}
          aria-label="سرویس‌دهنده‌ی صدا"
          className="flex flex-col gap-2.5"
        >
          <span className="text-sm font-bold text-ink">سرویس‌دهنده‌ی صدا</span>
          <div className="grid gap-3 md:grid-cols-2">
            {PROVIDER_CARDS.map((item) => (
              <Radio
                key={item.id}
                value={item.id}
                className={({isSelected, isFocusVisible}) =>
                  cn(
                    'flex cursor-pointer items-start gap-3 rounded-2xl border-2 p-4 text-start transition outline-none',
                    isSelected
                      ? 'border-ink bg-paper/80 shadow-xs'
                      : 'border-line bg-surface hover:border-ink/30',
                    isFocusVisible && 'ring-4 ring-accent/30'
                  )
                }
              >
                {({isSelected}) => (
                  <>
                    <span
                      aria-hidden="true"
                      className={cn(
                        'mt-0.5 grid size-5 shrink-0 place-items-center rounded-full border-2 transition',
                        isSelected ? 'border-ink bg-ink text-paper' : 'border-line bg-surface'
                      )}
                    >
                      {isSelected && <Check className="size-3 stroke-[3]" />}
                    </span>
                    <div className="flex min-w-0 flex-1 flex-col gap-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="text-sm font-bold text-ink">
                          <BidiText>{item.title}</BidiText>
                        </span>
                        {item.badge && <Badge variant="accent">{item.badge}</Badge>}
                      </div>
                      <p className="text-xs leading-relaxed text-ink-soft">
                        <BidiText>{item.description}</BidiText>
                      </p>
                    </div>
                  </>
                )}
              </Radio>
            ))}
          </div>
        </RadioGroup>

        {/* Host & Guest Voices */}
        <div className="grid gap-5 lg:grid-cols-2">
          <div className="flex items-end gap-2.5">
            {voiceOptions.length > 0 ? (
              <Select
                label="صدای میزبان"
                options={voiceOptions}
                value={hostVoice || null}
                onChange={(next) => {
                  setHostVoice(next);
                  setSavedBanner(false);
                }}
                placeholder="انتخاب صدای میزبان"
                className="min-w-0 flex-1"
              />
            ) : (
              <TextField
                label="صدای میزبان"
                ltr
                value={hostVoice}
                onChange={(next) => {
                  setHostVoice(next);
                  setSavedBanner(false);
                }}
                placeholder="alloy"
                className="min-w-0 flex-1"
              />
            )}
            <VoiceSampleButton key={hostVoice} voice={hostVoice} />
          </div>

          <div className="flex items-end gap-2.5">
            {voiceOptions.length > 0 ? (
              <Select
                label="صدای مهمان"
                options={voiceOptions}
                value={guestVoice || null}
                onChange={(next) => {
                  setGuestVoice(next);
                  setSavedBanner(false);
                }}
                placeholder="انتخاب صدای مهمان"
                className="min-w-0 flex-1"
              />
            ) : (
              <TextField
                label="صدای مهمان"
                ltr
                value={guestVoice}
                onChange={(next) => {
                  setGuestVoice(next);
                  setSavedBanner(false);
                }}
                placeholder="nova"
                className="min-w-0 flex-1"
              />
            )}
            <VoiceSampleButton key={guestVoice} voice={guestVoice} />
          </div>
        </div>

        {/* Speed slider (0.7 – 1.5) */}
        <div className="flex flex-col gap-2.5 rounded-2xl border border-line bg-paper/60 p-4 sm:p-5">
          <div className="flex items-center justify-between gap-2 text-sm">
            <span className="font-bold text-ink">سرعت گفتار</span>
            <span className="font-bold text-accent">{toFaNumber(speed)}×</span>
          </div>
          <div className="flex items-center gap-3">
            <AriaButton
              type="button"
              aria-label="کاهش سرعت گفتار"
              isDisabled={speed <= updateVoiceSettingsBodySpeedMin}
              onPress={() => {
                setSpeed((prev) => clampSpeed(prev - SPEED_STEP));
                setSavedBanner(false);
              }}
              className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full border border-line bg-surface text-ink transition outline-none hover:border-ink/40 focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-40"
            >
              <Minus className="size-3.5" />
            </AriaButton>

            <Slider
              aria-label="سرعت گفتار"
              minValue={updateVoiceSettingsBodySpeedMin}
              maxValue={updateVoiceSettingsBodySpeedMax}
              step={SPEED_STEP}
              value={speed}
              onChange={(val) => {
                setSpeed(clampSpeed(val));
                setSavedBanner(false);
              }}
              className="flex flex-1 items-center"
            >
              <SliderTrack className="relative h-6 w-full cursor-pointer">
                {({state}) => (
                  <>
                    <div className="absolute inset-x-0 top-1/2 h-1.5 -translate-y-1/2 rounded-full bg-line" />
                    <div
                      className="absolute start-0 top-1/2 h-1.5 -translate-y-1/2 rounded-full bg-accent"
                      style={{width: `${state.getThumbPercent(0) * 100}%`}}
                    />
                    <SliderThumb className="top-1/2 size-4.5 rounded-full border-2 border-accent bg-surface shadow-sm outline-none focus-visible:ring-4 focus-visible:ring-accent/30" />
                  </>
                )}
              </SliderTrack>
            </Slider>

            <AriaButton
              type="button"
              aria-label="افزایش سرعت گفتار"
              isDisabled={speed >= updateVoiceSettingsBodySpeedMax}
              onPress={() => {
                setSpeed((prev) => clampSpeed(prev + SPEED_STEP));
                setSavedBanner(false);
              }}
              className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full border border-line bg-surface text-ink transition outline-none hover:border-ink/40 focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-40"
            >
              <Plus className="size-3.5" />
            </AriaButton>
          </div>
          <div className="flex items-center justify-between text-xs font-medium text-ink-soft">
            <span>آرام‌تر ({toFaNumber(updateVoiceSettingsBodySpeedMin)}×)</span>
            <span>عادی ({toFaNumber(1)}×)</span>
            <span>تندتر ({toFaNumber(updateVoiceSettingsBodySpeedMax)}×)</span>
          </div>
        </div>

        {/* OpenAI-compatible extra fields */}
        {provider === 'openai_compatible' && (
          <div className="grid gap-4 rounded-2xl border border-line bg-paper/50 p-4 sm:p-5 md:grid-cols-2">
            <TextField
              label="آدرس سرور (Base URL)"
              type="url"
              ltr
              isRequired
              value={baseUrl}
              onChange={(next) => {
                setBaseUrl(next);
                setSavedBanner(false);
              }}
              placeholder="https://api.openai.com/v1"
            />

            <TextField
              label="نام مدل"
              ltr
              value={model}
              onChange={(next) => {
                setModel(next);
                setSavedBanner(false);
              }}
              placeholder="tts-1"
            />

            <div className="flex flex-col gap-2 md:col-span-2">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="text-xs font-semibold text-ink-soft">
                  کلید API به‌صورت رمزنگاری‌شده ذخیره می‌شود و دوباره نمایش داده نمی‌شود.
                </span>
                {settings.hasKey && (
                  <Badge variant="success">
                    <KeyRound className="size-3" aria-hidden="true" />
                    کلید ذخیره شده
                  </Badge>
                )}
              </div>
              <TextField
                label="کلید API"
                type="password"
                ltr
                autoComplete="off"
                value={apiKey}
                onChange={(next) => {
                  setApiKey(next);
                  setSavedBanner(false);
                }}
                placeholder={settings.hasKey ? 'خالی بگذار تا کلید فعلی بماند' : 'sk-...'}
              />
            </div>
          </div>
        )}

        {/* Feedback alerts */}
        {formError && (
          <div
            role="alert"
            className="flex items-start gap-2.5 rounded-2xl border border-danger/25 bg-danger-soft px-4 py-3 text-sm text-danger"
          >
            <AlertCircle className="mt-0.5 size-4 shrink-0" />
            <span>
              <BidiText>{formError}</BidiText>
            </span>
          </div>
        )}

        {savedBanner && (
          <div
            role="status"
            className="flex items-center gap-2 rounded-2xl border border-emerald-200 bg-success-soft px-4 py-3 text-sm font-semibold text-success"
          >
            <CheckCircle2 className="size-4 shrink-0" />
            <span>تنظیمات صدا و پادکست ذخیره شد.</span>
          </div>
        )}

        {testFeedback && (
          <div
            role="status"
            className={cn(
              'flex items-start gap-2.5 rounded-2xl border px-4 py-3 text-sm',
              testFeedback.kind === 'result' && testFeedback.result.ok
                ? 'border-emerald-200 bg-success-soft text-success'
                : 'border-danger/25 bg-danger-soft text-danger'
            )}
          >
            {testFeedback.kind === 'result' && testFeedback.result.ok ? (
              <CheckCircle2 className="mt-0.5 size-4 shrink-0" />
            ) : (
              <AlertCircle className="mt-0.5 size-4 shrink-0" />
            )}
            <div className="flex min-w-0 flex-1 flex-col gap-0.5">
              {testFeedback.kind === 'result' ? (
                <>
                  <span className="font-bold">
                    {testFeedback.result.ok ? 'تست صدا موفق بود' : 'تست صدا ناموفق بود'}
                    {testFeedback.result.latencyMs != null &&
                      ` · ${toFaNumber(testFeedback.result.latencyMs)} میلی‌ثانیه`}
                  </span>
                  {testFeedback.result.error && (
                    <p className="text-xs opacity-90">
                      <BidiText>{testFeedback.result.error}</BidiText>
                    </p>
                  )}
                </>
              ) : (
                <>
                  <span className="font-bold">خطا در تست صدا</span>
                  <p className="text-xs opacity-90">
                    <BidiText>{testFeedback.message}</BidiText>
                  </p>
                </>
              )}
            </div>
          </div>
        )}

        {/* Actions */}
        <div className="flex flex-wrap items-center gap-3 pt-1">
          <Button type="submit" variant="primary" size="md" isPending={updateMutation.isPending}>
            ذخیره تنظیمات
          </Button>

          <Button
            type="button"
            variant="outline"
            size="md"
            isPending={testMutation.isPending}
            isDisabled={updateMutation.isPending}
            onPress={() => {
              setTestFeedback(null);
              testMutation.mutate();
            }}
          >
            <Volume2 className="size-4" />
            تست صدا
          </Button>

          {isDirty && (
            <span className="text-xs font-medium text-ink-soft">
              تغییرات ذخیره‌نشده داری؛ برای تست تنظیمات جدید ابتدا ذخیره کن.
            </span>
          )}
        </div>
      </Card>
    </form>
  );
}

export const VoiceSettingsSection = () => {
  const voiceQuery = useGetVoiceSettings();

  if (voiceQuery.isPending) {
    return <Card className="h-80 animate-pulse bg-surface/70" />;
  }

  if (voiceQuery.error || voiceQuery.data?.status !== 200) {
    return (
      <Card className="flex flex-col items-start gap-4 p-6">
        <div className="flex items-center gap-2 text-danger">
          <AlertCircle className="size-5 shrink-0" />
          <h2 className="font-bold">دریافت تنظیمات صدا انجام نشد</h2>
        </div>
        {voiceQuery.error && <p className="text-sm text-ink-soft">{voiceQuery.error.message}</p>}
        <Button type="button" variant="outline" size="sm" onPress={() => void voiceQuery.refetch()}>
          <RefreshCw className="size-3.5" />
          تلاش دوباره
        </Button>
      </Card>
    );
  }

  const settings = voiceQuery.data.data;

  return (
    <VoiceSettingsForm
      key={`${settings.provider}:${settings.hostVoice}:${settings.guestVoice}:${settings.speed ?? DEFAULT_SPEED}:${settings.hasKey}`}
      settings={settings}
    />
  );
};
