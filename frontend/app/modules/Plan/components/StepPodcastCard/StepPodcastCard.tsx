import {useQueryClient} from '@tanstack/react-query';
import {Link} from '@tanstack/react-router';
import {
  AlertCircle,
  ChevronDown,
  Headphones,
  Loader2,
  MoreVertical,
  Pause,
  Play,
  RefreshCw,
  RotateCcw,
  RotateCw,
  ScrollText
} from 'lucide-react';
import {useEffect, useMemo, useRef, useState} from 'react';
import {
  Button as AriaButton,
  Disclosure,
  DisclosurePanel,
  Menu,
  MenuItem,
  MenuTrigger,
  Popover,
  Slider,
  SliderThumb,
  SliderTrack
} from 'react-aria-components';
import {cn} from 'tailwind-variants';

import {
  getGetPodcastAudioUrl,
  getGetStepPodcastQueryKey,
  useCreateStepPodcast,
  useGetStepPodcast
} from '@API/Proxy/endpoints/podcast/podcast';
import type {Podcast, PodcastLine} from '@API/Proxy/types';
import {McpAwaitingNotice} from '@Settings/modules/Mcp/components/McpAwaitingNotice';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {ProgressBar} from '@components/ui/ProgressBar';
import {claimAudioPlayback, releaseAudioPlayback} from '@libs/Audio';
import {ApiError} from '@libs/Http';
import {toFaDigits, toFaNumber} from '@utils/number';
import {usePollingGuard} from '@utils/usePollingTimeout';

const LENGTH_OPTIONS = [3, 6, 10] as const;
const DEFAULT_MINUTES = 6;
const SPEED_OPTIONS = [0.75, 1, 1.25, 1.5, 1.75, 2] as const;
const SKIP_SECONDS = 15;

export type StepPodcastCardProps = {
  stepId: string;
  autoFocusPodcast?: boolean;
  onPlayingChange?: (playing: boolean) => void;
  className?: string;
};

const formatTimeFa = (seconds: number): string => {
  const safe = Number.isFinite(seconds) && seconds > 0 ? Math.floor(seconds) : 0;
  const hrs = Math.floor(safe / 3600);
  const mins = Math.floor((safe % 3600) / 60);
  const secs = safe % 60;
  const pad = (n: number) => String(n).padStart(2, '0');
  const raw = hrs > 0 ? `${pad(hrs)}:${pad(mins)}:${pad(secs)}` : `${pad(mins)}:${pad(secs)}`;
  return toFaDigits(raw);
};

function PodcastErrorAlert({error}: {error: unknown}) {
  if (!error) return null;
  const apiErr = error instanceof ApiError ? error : null;

  return (
    <div
      role="alert"
      className="flex items-start gap-2.5 rounded-2xl border border-danger/25 bg-danger-soft px-4 py-3 text-sm text-danger"
    >
      <AlertCircle className="mt-0.5 size-4 shrink-0" />
      <div className="flex flex-col gap-1 leading-relaxed">
        {apiErr?.code === 'voice_not_configured' ? (
          <p>
            سرویس صدا و پادکست هنوز آماده یا تنظیم نشده است.{' '}
            <Link to="/settings/voice" className="font-bold text-ink underline underline-offset-4">
              رفتن به تنظیمات صدا و پادکست
            </Link>
          </p>
        ) : apiErr?.code === 'ai_not_configured' ? (
          <p>
            برای نوشتن متن پادکست، مدل هوش مصنوعی باید تنظیم باشد.{' '}
            <Link to="/settings/models" className="font-bold text-ink underline underline-offset-4">
              رفتن به تنظیمات مدل‌ها
            </Link>
          </p>
        ) : apiErr?.code === 'podcast_generating' ? (
          <p>پادکست این قدم همین الان در حال ساخت است.</p>
        ) : apiErr?.status === 429 ? (
          <p>
            سهمیه‌ی رایگان امروزت تمام شده است. می‌توانی در{' '}
            <Link to="/settings/models" className="font-bold text-ink underline underline-offset-4">
              تنظیمات مدل‌ها
            </Link>{' '}
            کلید شخصی اضافه کنی.
          </p>
        ) : (
          <p>
            <BidiText>{apiErr?.message || 'خطایی هنگام ساخت پادکست پیش آمد. دوباره تلاش کن.'}</BidiText>
          </p>
        )}
      </div>
    </div>
  );
}

function LengthSelector({
  value,
  onChange,
  disabled
}: {
  value: number;
  onChange: (minutes: number) => void;
  disabled?: boolean;
}) {
  return (
    <div
      role="radiogroup"
      aria-label="مدت زمان پادکست"
      className="inline-flex items-center gap-1 rounded-full border border-line bg-paper p-1"
    >
      {LENGTH_OPTIONS.map((minutes) => {
        const selected = value === minutes;
        return (
          <button
            key={minutes}
            type="button"
            role="radio"
            aria-checked={selected}
            disabled={disabled}
            onClick={() => onChange(minutes)}
            className={cn(
              'h-8 cursor-pointer rounded-full px-3 text-xs font-bold transition outline-none focus-visible:ring-2 focus-visible:ring-accent/40 disabled:cursor-not-allowed disabled:opacity-50',
              selected ? 'bg-ink text-paper shadow-xs' : 'text-ink-soft hover:text-ink'
            )}
          >
            {toFaNumber(minutes)} دقیقه
          </button>
        );
      })}
    </div>
  );
}

function ReadyPodcastPlayer({
  podcast,
  onRegenerate,
  isRegenerating,
  onPlayingChange
}: {
  podcast: Podcast;
  onRegenerate: (minutes: number) => void;
  isRegenerating: boolean;
  onPlayingChange?: (playing: boolean) => void;
}) {
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const transcriptListRef = useRef<HTMLDivElement | null>(null);
  const lineRefs = useRef<Array<HTMLButtonElement | null>>([]);
  const onPlayingChangeRef = useRef(onPlayingChange);

  const [isPlaying, setIsPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(podcast.durationSec ?? 0);
  const [seekingTime, setSeekingTime] = useState<number | null>(null);
  const [playbackRate, setPlaybackRate] = useState<number>(1);
  const [audioError, setAudioError] = useState(false);

  const audioSrc = podcast.audioUrl ?? (podcast.id ? getGetPodcastAudioUrl(podcast.id) : undefined);

  useEffect(() => {
    onPlayingChangeRef.current = onPlayingChange;
  }, [onPlayingChange]);

  useEffect(() => {
    onPlayingChangeRef.current?.(isPlaying);
  }, [isPlaying]);

  useEffect(() => {
    const audio = audioRef.current;
    return () => {
      if (audio) {
        audio.pause();
        releaseAudioPlayback(audio);
      }
      onPlayingChangeRef.current?.(false);
    };
  }, []);

  useEffect(() => {
    const audio = audioRef.current;
    if (audio) {
      audio.playbackRate = playbackRate;
    }
  }, [playbackRate]);

  const effectiveDuration = duration > 0 ? duration : (podcast.durationSec ?? 0);
  const displayTime = seekingTime ?? currentTime;

  const activeLineIndex = useMemo(() => {
    const lines = podcast.transcript;
    if (!lines || lines.length === 0) return -1;
    if (displayTime <= 0 && !isPlaying) return -1;
    let found = -1;
    for (let i = 0; i < lines.length; i += 1) {
      if (lines[i].startSec <= displayTime + 0.15) {
        found = i;
      } else {
        break;
      }
    }
    return found;
  }, [podcast.transcript, displayTime, isPlaying]);

  useEffect(() => {
    if (!isPlaying || activeLineIndex < 0) return;
    const container = transcriptListRef.current;
    const activeEl = lineRefs.current[activeLineIndex];
    if (!container || !activeEl) return;

    const top = activeEl.offsetTop - container.offsetTop;
    const targetScroll = top - container.clientHeight / 2 + activeEl.clientHeight / 2;
    container.scrollTo({top: Math.max(0, targetScroll), behavior: 'smooth'});
  }, [activeLineIndex, isPlaying]);

  const handleTogglePlay = () => {
    const audio = audioRef.current;
    if (!audio || !audioSrc) return;
    setAudioError(false);

    if (audio.paused) {
      claimAudioPlayback(audio);
      void audio.play().catch(() => {
        releaseAudioPlayback(audio);
        setAudioError(true);
      });
    } else {
      audio.pause();
    }
  };

  const handleSkip = (deltaSec: number) => {
    const audio = audioRef.current;
    if (!audio) return;
    const maxTime =
      Number.isFinite(audio.duration) && audio.duration > 0 ? audio.duration : effectiveDuration;
    const next = Math.max(0, Math.min(maxTime || Infinity, audio.currentTime + deltaSec));
    audio.currentTime = next;
    setCurrentTime(next);
  };

  const handleSeekCommit = (val: number) => {
    const audio = audioRef.current;
    if (audio) {
      audio.currentTime = val;
    }
    setCurrentTime(val);
    setSeekingTime(null);
  };

  const handleTranscriptClick = (line: PodcastLine) => {
    const audio = audioRef.current;
    if (!audio || !audioSrc) return;
    setAudioError(false);
    audio.currentTime = line.startSec;
    setCurrentTime(line.startSec);
    if (audio.paused) {
      claimAudioPlayback(audio);
      void audio.play().catch(() => {
        releaseAudioPlayback(audio);
        setAudioError(true);
      });
    }
  };

  return (
    <div className="flex flex-col gap-4">
      <audio
        ref={audioRef}
        src={audioSrc}
        preload="metadata"
        onLoadedMetadata={(event) => {
          const d = event.currentTarget.duration;
          if (Number.isFinite(d) && d > 0) setDuration(d);
          event.currentTarget.playbackRate = playbackRate;
        }}
        onTimeUpdate={(event) => {
          setCurrentTime(event.currentTarget.currentTime);
        }}
        onPlay={() => {
          if (audioRef.current) claimAudioPlayback(audioRef.current);
          setIsPlaying(true);
        }}
        onPause={() => {
          if (audioRef.current) releaseAudioPlayback(audioRef.current);
          setIsPlaying(false);
        }}
        onEnded={() => {
          if (audioRef.current) releaseAudioPlayback(audioRef.current);
          setIsPlaying(false);
        }}
        onError={() => {
          if (audioRef.current) releaseAudioPlayback(audioRef.current);
          setIsPlaying(false);
          setAudioError(true);
        }}
      />

      {/* Header */}
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 items-center gap-2.5">
          <span className="grid size-9 shrink-0 place-items-center rounded-xl bg-accent-soft text-accent">
            <Headphones className="size-4.5" aria-hidden="true" />
          </span>
          <div className="min-w-0">
            <h2 className="truncate text-sm font-black text-ink sm:text-base">
              <BidiText>{podcast.title || 'پادکست این قدم'}</BidiText>
            </h2>
            {effectiveDuration > 0 && (
              <span className="text-xs font-semibold text-ink-soft">
                مدت زمان: {formatTimeFa(effectiveDuration)}
              </span>
            )}
          </div>
        </div>

        <MenuTrigger>
          <AriaButton
            type="button"
            aria-label="گزینه‌های پادکست"
            isDisabled={isRegenerating}
            className="grid size-9 shrink-0 cursor-pointer place-items-center rounded-full text-ink-soft transition outline-none hover:bg-paper hover:text-ink focus-visible:ring-2 focus-visible:ring-accent/40 disabled:opacity-50"
          >
            <MoreVertical className="size-4" />
          </AriaButton>
          <Popover
            placement="bottom end"
            className="motion-popover z-50 min-w-48 overflow-hidden rounded-2xl border border-line bg-surface p-1.5 shadow-lg"
          >
            <Menu
              onAction={(key) => {
                const mins = Number(key);
                if (Number.isFinite(mins)) onRegenerate(mins);
              }}
              className="outline-none"
            >
              {LENGTH_OPTIONS.map((minutes) => (
                <MenuItem
                  key={minutes}
                  id={String(minutes)}
                  className="flex cursor-pointer items-center gap-2 rounded-xl px-3 py-2 text-sm font-semibold text-ink outline-none transition data-[focused]:bg-paper"
                >
                  <RefreshCw className="size-3.5 text-ink-soft" />
                  <span>ساخت دوباره ({toFaNumber(minutes)} دقیقه)</span>
                </MenuItem>
              ))}
            </Menu>
          </Popover>
        </MenuTrigger>
      </div>

      {/* Controls & seek bar */}
      <div className="flex flex-col gap-3 rounded-2xl border border-line bg-paper/70 p-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            {/* -15s (back toward RTL start / right) */}
            <AriaButton
              type="button"
              aria-label="۱۵ ثانیه به عقب"
              onPress={() => handleSkip(-SKIP_SECONDS)}
              className="inline-flex h-9 cursor-pointer items-center gap-1 rounded-full border border-line bg-surface px-3 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-2 focus-visible:ring-accent/40"
            >
              <RotateCw className="size-3.5" aria-hidden="true" />
              <span>{toFaNumber(SKIP_SECONDS)}−</span>
            </AriaButton>

            {/* Play / Pause */}
            <AriaButton
              type="button"
              aria-label={isPlaying ? 'توقف پخش' : 'پخش پادکست'}
              isDisabled={!audioSrc}
              onPress={handleTogglePlay}
              className="grid size-11 cursor-pointer place-items-center rounded-full bg-ink text-paper shadow-xs transition outline-none hover:bg-ink/90 focus-visible:ring-4 focus-visible:ring-accent/30 disabled:opacity-50"
            >
              {isPlaying ? (
                <Pause className="size-5 fill-current" />
              ) : (
                <Play className="size-5 fill-current" />
              )}
            </AriaButton>

            {/* +15s (forward toward RTL end / left) */}
            <AriaButton
              type="button"
              aria-label="۱۵ ثانیه به جلو"
              onPress={() => handleSkip(SKIP_SECONDS)}
              className="inline-flex h-9 cursor-pointer items-center gap-1 rounded-full border border-line bg-surface px-3 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-2 focus-visible:ring-accent/40"
            >
              <span>+{toFaNumber(SKIP_SECONDS)}</span>
              <RotateCcw className="size-3.5" aria-hidden="true" />
            </AriaButton>
          </div>

          {/* Speed selector */}
          <MenuTrigger>
            <AriaButton
              type="button"
              aria-label={`سرعت پخش ${toFaNumber(playbackRate)} برابر`}
              className="inline-flex h-9 cursor-pointer items-center gap-1 rounded-full border border-line bg-surface px-3.5 text-xs font-bold text-ink transition outline-none hover:border-ink/40 focus-visible:ring-2 focus-visible:ring-accent/40"
            >
              <span>{toFaNumber(playbackRate)}×</span>
            </AriaButton>
            <Popover
              placement="bottom end"
              className="motion-popover z-50 min-w-28 overflow-hidden rounded-2xl border border-line bg-surface p-1.5 shadow-lg"
            >
              <Menu
                selectionMode="single"
                selectedKeys={[String(playbackRate)]}
                onAction={(key) => {
                  const rate = Number(key);
                  if (Number.isFinite(rate)) setPlaybackRate(rate);
                }}
                className="outline-none"
              >
                {SPEED_OPTIONS.map((rate) => (
                  <MenuItem
                    key={rate}
                    id={String(rate)}
                    className={cn(
                      'flex cursor-pointer items-center justify-between rounded-xl px-3 py-1.5 text-xs font-bold text-ink outline-none transition data-[focused]:bg-paper',
                      playbackRate === rate && 'text-accent'
                    )}
                  >
                    <span>{toFaNumber(rate)}×</span>
                  </MenuItem>
                ))}
              </Menu>
            </Popover>
          </MenuTrigger>
        </div>

        {/* Seek slider + Persian times */}
        <div className="flex flex-col gap-1">
          <Slider
            aria-label="موقعیت پخش پادکست"
            minValue={0}
            maxValue={Math.max(effectiveDuration, 1)}
            step={0.5}
            value={Math.min(displayTime, Math.max(effectiveDuration, 1))}
            onChange={(val) => setSeekingTime(val)}
            onChangeEnd={handleSeekCommit}
            isDisabled={!audioSrc || effectiveDuration <= 0}
            className="flex w-full items-center"
          >
            <SliderTrack className="relative h-6 w-full cursor-pointer">
              {({state}) => (
                <>
                  <div className="absolute inset-x-0 top-1/2 h-1.5 -translate-y-1/2 rounded-full bg-line" />
                  <div
                    className="absolute start-0 top-1/2 h-1.5 -translate-y-1/2 rounded-full bg-accent"
                    style={{width: `${state.getThumbPercent(0) * 100}%`}}
                  />
                  <SliderThumb className="top-1/2 size-4 rounded-full border-2 border-accent bg-surface shadow-sm outline-none focus-visible:ring-4 focus-visible:ring-accent/30" />
                </>
              )}
            </SliderTrack>
          </Slider>

          <div className="flex items-center justify-between text-xs font-semibold text-ink-soft tabular-nums">
            <span>{formatTimeFa(displayTime)}</span>
            <span>{formatTimeFa(effectiveDuration)}</span>
          </div>
        </div>

        {audioError && (
          <p role="alert" className="text-xs font-semibold text-danger">
            پخش فایل صوتی انجام نشد. صفحه را تازه کن یا دوباره تلاش کن.
          </p>
        )}
      </div>

      {/* Synced transcript */}
      {podcast.transcript.length > 0 && (
        <Disclosure defaultExpanded className="overflow-hidden rounded-2xl border border-line bg-paper/40">
          {({isExpanded}) => (
            <>
              <AriaButton
                slot="trigger"
                className="flex w-full cursor-pointer items-center justify-between gap-2 px-4 py-3 text-start transition outline-none hover:bg-paper/80 focus-visible:ring-4 focus-visible:ring-inset focus-visible:ring-accent/30"
              >
                <span className="inline-flex items-center gap-2 text-xs font-bold text-ink">
                  <ScrollText className="size-4 text-ink-soft" aria-hidden="true" />
                  متن هماهنگ گفتگو
                  <Badge variant="neutral">{toFaNumber(podcast.transcript.length)} بخش</Badge>
                </span>
                <ChevronDown
                  className={cn(
                    'size-4 text-ink-soft transition-transform duration-200',
                    isExpanded && 'rotate-180'
                  )}
                />
              </AriaButton>
              <DisclosurePanel className="border-t border-line">
                <div
                  ref={transcriptListRef}
                  className="flex max-h-96 flex-col gap-2.5 overflow-y-auto bg-paper/40 px-3 py-4 sm:px-4"
                >
                  {podcast.transcript.map((line, index) => {
                    const isActive = index === activeLineIndex;
                    const isHost = line.speaker === 'host';
                    const speakerLabel = line.speakerName?.trim() || (isHost ? 'میزبان' : 'مهمان');
                    const prev = index > 0 ? podcast.transcript[index - 1] : undefined;
                    const isFirstInRun = prev?.speaker !== line.speaker;

                    return (
                      <div
                        key={`${line.startSec}-${index}`}
                        className={cn(
                          'flex items-end gap-2',
                          // Host on the start (right in RTL), guest on the end side — like a chat.
                          isHost ? 'flex-row' : 'flex-row-reverse',
                          !isFirstInRun && '-mt-1'
                        )}
                      >
                        <span
                          aria-hidden="true"
                          className={cn(
                            'grid size-7 shrink-0 place-items-center rounded-full text-[11px] font-black',
                            isHost ? 'bg-accent/15 text-accent' : 'bg-emerald-600/15 text-emerald-700',
                            !isFirstInRun && 'invisible'
                          )}
                        >
                          {speakerLabel.trim().charAt(0)}
                        </span>
                        <button
                          ref={(el) => {
                            lineRefs.current[index] = el;
                          }}
                          type="button"
                          onClick={() => handleTranscriptClick(line)}
                          aria-current={isActive ? 'true' : undefined}
                          className={cn(
                            'flex max-w-[85%] cursor-pointer flex-col gap-1 rounded-2xl px-3.5 py-2.5 text-start shadow-2xs transition duration-200 outline-none focus-visible:ring-2 focus-visible:ring-accent/40 active:scale-[0.99] sm:max-w-[75%]',
                            isHost
                              ? 'rounded-ss-md bg-surface ring-1 ring-line'
                              : 'rounded-se-md bg-emerald-600/[0.08] ring-1 ring-emerald-700/15',
                            isActive &&
                              (isHost
                                ? 'bg-accent-soft/60 ring-2 ring-accent/50'
                                : 'ring-2 ring-emerald-600/45'),
                            !isActive && 'hover:brightness-[0.98]'
                          )}
                        >
                          {isFirstInRun && (
                            <span
                              className={cn('text-xs font-bold', isHost ? 'text-accent' : 'text-emerald-700')}
                            >
                              <BidiText>{speakerLabel}</BidiText>
                            </span>
                          )}
                          <p
                            className={cn(
                              'text-sm leading-relaxed',
                              isActive ? 'font-semibold text-ink' : 'text-ink/80'
                            )}
                          >
                            <BidiText>{line.text}</BidiText>
                          </p>
                          <span className="self-end text-[10px] font-semibold text-ink-soft tabular-nums">
                            {formatTimeFa(line.startSec)}
                          </span>
                        </button>
                      </div>
                    );
                  })}
                </div>
              </DisclosurePanel>
            </>
          )}
        </Disclosure>
      )}
    </div>
  );
}

export const StepPodcastCard = ({
  stepId,
  autoFocusPodcast,
  onPlayingChange,
  className
}: StepPodcastCardProps) => {
  const queryClient = useQueryClient();
  const cardRef = useRef<HTMLDivElement | null>(null);
  const [minutes, setMinutes] = useState<number>(DEFAULT_MINUTES);

  const podcastPoll = usePollingGuard();

  const podcastQuery = useGetStepPodcast(stepId, {
    query: {
      enabled: Boolean(stepId),
      retry: (count, error) => error.status !== 404 && count < 2,
      refetchInterval: (query) => {
        const res = query.state.data;
        if (res?.status !== 200) return false;
        return podcastPoll.poll(res.data.status === 'generating' ? 'generating' : false, 2500);
      }
    }
  });

  const createMutation = useCreateStepPodcast({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          queryClient.setQueryData(getGetStepPodcastQueryKey(stepId), {
            status: 200 as const,
            data: res.data,
            headers: res.headers
          });
        }
      },
      onError: (err) => {
        if (err instanceof ApiError && err.code === 'podcast_generating') {
          void queryClient.invalidateQueries({queryKey: getGetStepPodcastQueryKey(stepId)});
        }
      }
    }
  });

  useEffect(() => {
    if (!autoFocusPodcast || !cardRef.current) return;
    cardRef.current.scrollIntoView({behavior: 'smooth', block: 'center'});
  }, [autoFocusPodcast]);

  const podcast = podcastQuery.data?.status === 200 ? podcastQuery.data.data : undefined;

  const handleGenerate = (regenerate: boolean, targetMinutes: number) => {
    createMutation.mutate({
      stepId,
      data: {
        minutes: targetMinutes,
        ...(regenerate ? {regenerate: true} : {})
      }
    });
  };

  if (podcastQuery.isPending) {
    return <Card className={cn('h-20 animate-pulse bg-surface/70', className)} />;
  }

  if (podcastQuery.error && podcastQuery.error.status !== 404) {
    return null;
  }

  const status = podcast?.status ?? 'idle';

  return (
    <div ref={cardRef} className={className}>
      <Card className={cn('flex flex-col gap-4 p-4 sm:p-5', autoFocusPodcast && 'ring-2 ring-accent/40')}>
        {createMutation.error && <PodcastErrorAlert error={createMutation.error} />}

        {status === 'idle' && (
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="flex items-center gap-3">
              <span className="grid size-10 shrink-0 place-items-center rounded-2xl bg-accent-soft text-accent">
                <Headphones className="size-5" aria-hidden="true" />
              </span>
              <div className="flex flex-col gap-0.5">
                <h2 className="text-sm font-black text-ink sm:text-base">پادکست این قدم</h2>
                <p className="text-xs text-ink-soft">
                  گفتگوی دو‌نفره‌ی فارسی برای گوش دادن و مرور سریع مطالب این قدم
                </p>
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2.5">
              <LengthSelector value={minutes} onChange={setMinutes} disabled={createMutation.isPending} />
              <Button
                type="button"
                variant="primary"
                size="sm"
                isPending={createMutation.isPending}
                onPress={() => handleGenerate(false, minutes)}
              >
                <Headphones className="size-4" />
                ساخت پادکست این قدم
              </Button>
            </div>
          </div>
        )}

        {status === 'generating' && (
          <div className="flex flex-col gap-3">
            <div className="flex items-center justify-between gap-3">
              <div className="flex items-center gap-2.5">
                <span className="grid size-9 shrink-0 place-items-center rounded-xl bg-accent-soft text-accent">
                  <Loader2 className="size-4.5 animate-spin" aria-hidden="true" />
                </span>
                <div>
                  <h2 className="text-sm font-black text-ink">در حال ساخت پادکست این قدم…</h2>
                  <p className="text-xs text-ink-soft">
                    نوشتن گفتگو و تبدیل به صدا ممکن است یکی دو دقیقه زمان ببرد.
                  </p>
                </div>
              </div>
              {podcast?.progress != null && podcast.progress > 0 && (
                <Badge variant="accent">{toFaNumber(podcast.progress)}٪</Badge>
              )}
            </div>

            <ProgressBar
              aria-label="پیشرفت ساخت پادکست"
              value={podcast?.progress ?? 0}
              maxValue={100}
              isIndeterminate={podcast?.progress == null || podcast.progress <= 0}
              size="sm"
              tone="accent"
            />

            <McpAwaitingNotice compact taskLabel="ساخت پادکست" />

            <div className="flex flex-wrap items-center justify-between gap-2">
              {podcastPoll.isTimedOut ? (
                <span className="text-xs text-ink-soft">بررسی خودکار بعد از ۲ دقیقه متوقف شد.</span>
              ) : (
                <span />
              )}
              <Button
                type="button"
                variant={podcastPoll.isTimedOut ? 'primary' : 'outline'}
                size="sm"
                isDisabled={podcastQuery.isFetching}
                onPress={() => podcastPoll.checkNow(() => podcastQuery.refetch())}
              >
                <RefreshCw className={cn('size-3.5', podcastQuery.isFetching && 'animate-spin')} />
                بررسی وضعیت
              </Button>
            </div>
          </div>
        )}

        {status === 'failed' && (
          <div className="flex flex-col gap-3">
            <div className="flex items-start gap-2.5 text-danger">
              <AlertCircle className="mt-0.5 size-5 shrink-0" />
              <div className="flex flex-col gap-1">
                <h2 className="text-sm font-bold">ساخت پادکست انجام نشد</h2>
                <p className="text-xs leading-relaxed text-ink-soft">
                  {podcast?.error?.trim() ? (
                    <BidiText>{podcast.error.trim()}</BidiText>
                  ) : (
                    'مشکلی هنگام ساخت پادکست این قدم پیش آمد. دوباره تلاش کن.'
                  )}
                </p>
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2.5">
              <LengthSelector value={minutes} onChange={setMinutes} disabled={createMutation.isPending} />
              <Button
                type="button"
                variant="outline"
                size="sm"
                isPending={createMutation.isPending}
                onPress={() => handleGenerate(true, minutes)}
              >
                <RefreshCw className="size-3.5" />
                تلاش دوباره
              </Button>
            </div>
          </div>
        )}

        {status === 'ready' && podcast && (
          <ReadyPodcastPlayer
            key={podcast.id ?? podcast.audioUrl ?? stepId}
            podcast={podcast}
            onRegenerate={(targetMinutes) => handleGenerate(true, targetMinutes)}
            isRegenerating={createMutation.isPending}
            onPlayingChange={onPlayingChange}
          />
        )}
      </Card>
    </div>
  );
};
