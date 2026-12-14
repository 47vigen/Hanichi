import {createFileRoute} from '@tanstack/react-router';

import {ProfileSettingsPanel} from '@Settings/modules/Profile/components';

import {PageTitle} from '@components/ui/PageTitle';
import {PageHeader} from '@components/widget/AppBar';

export const Route = createFileRoute('/_protected/_page/profile')({
  component: ProfilePage
});

function ProfilePage() {
  return (
    <section className="flex flex-col gap-7 lg:gap-8">
      <PageHeader back={{to: '/', label: 'بازگشت به امروز'}} title="پروفایل" />

      <PageTitle
        title="پروفایل"
        subtitle="نام، آواتار، معرفی کوتاه و تنظیمات صفحه‌ی عمومی خودت را اینجا مدیریت کن."
      />

      <ProfileSettingsPanel />
    </section>
  );
}
