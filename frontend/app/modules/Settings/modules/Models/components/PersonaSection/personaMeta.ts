import type {LucideIcon} from 'lucide-react';
import {BookOpen, Brain, Coffee, Compass, Flame, Shield, Sparkles, Terminal} from 'lucide-react';

import type {AiPersonaTone} from '@API/Proxy/types';

export type PersonaAvatarKey =
  | 'sparkles'
  | 'shield'
  | 'terminal'
  | 'compass'
  | 'book'
  | 'flame'
  | 'brain'
  | 'coffee';

export const PERSONA_AVATAR_OPTIONS: ReadonlyArray<{
  key: PersonaAvatarKey;
  label: string;
  Icon: LucideIcon;
}> = [
  {key: 'sparkles', label: 'درخشش', Icon: Sparkles},
  {key: 'shield', label: 'سپر', Icon: Shield},
  {key: 'terminal', label: 'ترمینال', Icon: Terminal},
  {key: 'compass', label: 'قطب‌نما', Icon: Compass},
  {key: 'book', label: 'کتاب', Icon: BookOpen},
  {key: 'flame', label: 'شعله', Icon: Flame},
  {key: 'brain', label: 'ذهن', Icon: Brain},
  {key: 'coffee', label: 'قهوه', Icon: Coffee}
];

export const getPersonaAvatarIcon = (avatar: string): LucideIcon => {
  const found = PERSONA_AVATAR_OPTIONS.find((item) => item.key === avatar);
  return found ? found.Icon : Sparkles;
};

export const PERSONA_TONE_OPTIONS: ReadonlyArray<{
  value: AiPersonaTone;
  label: string;
}> = [
  {value: 'balanced', label: 'متعادل'},
  {value: 'friendly', label: 'دوستانه'},
  {value: 'strict', label: 'سخت‌گیر و چالشی'},
  {value: 'socratic', label: 'سقراطی'},
  {value: 'casual', label: 'خودمونی'},
  {value: 'concise', label: 'کوتاه و مستقیم'}
];

export const PERSONA_TONE_LABELS: Record<AiPersonaTone, string> = {
  balanced: 'متعادل',
  friendly: 'دوستانه',
  strict: 'سخت‌گیر و چالشی',
  socratic: 'سقراطی',
  casual: 'خودمونی',
  concise: 'کوتاه و مستقیم'
};

export const PERSONA_TRAIT_PRESETS: readonly string[] = [
  'مثال‌محور',
  'سؤال‌محور',
  'گام‌به‌گام',
  'عمیق و تئوریک',
  'تمرین‌محور',
  'کوتاه و بی‌حاشیه',
  'طنز ملایم',
  'سخت‌گیر روی کد تمیز'
];

export const MAX_PERSONA_TRAITS = 8;
