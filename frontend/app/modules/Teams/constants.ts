import type {TeamRole, TeamVisibility} from '@API/Proxy/types';

export type RoleMeta = {
  label: string;
  tone: 'accent' | 'ink' | 'neutral';
};

export const TEAM_ROLE_META: Record<TeamRole, RoleMeta> = {
  owner: {label: 'مالک', tone: 'ink'},
  manager: {label: 'مدیر', tone: 'accent'},
  member: {label: 'عضو', tone: 'neutral'}
};

export const ASSIGNABLE_ROLE_OPTIONS: Array<{id: TeamRole; label: string; description: string}> = [
  {id: 'member', label: 'عضو', description: 'دریافت پروژه‌های گروه و پیگیری یادگیری شخصی'},
  {id: 'manager', label: 'مدیر', description: 'مدیریت اعضا، دعوت، پروژه‌ها و تنظیمات گروه'}
];

export const INVITE_EXPIRY_OPTIONS: Array<{id: string; label: string}> = [
  {id: '1', label: '۱ روز'},
  {id: '3', label: '۳ روز'},
  {id: '7', label: '۷ روز'},
  {id: '14', label: '۱۴ روز'},
  {id: '30', label: '۳۰ روز'}
];

export const TEAM_VISIBILITY_META: Record<TeamVisibility, {label: string; description: string}> = {
  managers: {
    label: 'فقط مدیران',
    description: 'فقط مالک و مدیران پیشرفت همه‌ی اعضا را می‌بینند؛ هر عضو فقط پیشرفت خودش را می‌بیند.'
  },
  team: {
    label: 'همه‌ی اعضا',
    description:
      'همه‌ی اعضای گروه می‌توانند پیشرفت یکدیگر را در پروژه‌های گروه ببینند. یادداشت‌ها و حافظه همچنان خصوصی می‌مانند.'
  }
};

export const INVITE_ERROR_MESSAGES: Record<string, string> = {
  invite_expired: 'این لینک دعوت منقضی شده است. از مدیر گروه بخواهید لینک تازه‌ای بسازد.',
  invite_used: 'این لینک دعوت قبلاً استفاده شده است.',
  already_member: 'شما هم‌اکنون عضو این گروه هستید.',
  not_found: 'این لینک دعوت معتبر نیست یا لغو شده است.'
};

export const TEAM_PROJECT_ERROR_MESSAGES: Record<string, string> = {
  plan_not_ready: 'برنامه‌ی این پروژه هنوز آماده نیست. ابتدا تست سطح را کامل کنید و برنامه را بسازید.',
  content_not_ready: 'اول همهٔ درس‌ها و تمرین‌های پروژه باید ساخته شده باشند.',
  already_shared: 'این پروژه قبلاً با این گروه به اشتراک گذاشته شده است.'
};
