import {Link} from '@tanstack/react-router';
import {AlertCircle, RefreshCw, RotateCcw} from 'lucide-react';
import {useState} from 'react';

import {useRetryAssessment, useStartAssessment} from '@API/Proxy/endpoints/assessment/assessment';
import type {Assessment, AssessmentStage} from '@API/Proxy/types';

import {Badge} from '@components/ui/Badge';
import {BidiText} from '@components/ui/BidiText';
import {Button} from '@components/ui/Button';
import {Card} from '@components/ui/Card';
import {Dialog} from '@components/ui/Dialog';

const FAILED_STAGE_LABEL: Record<AssessmentStage, string> = {
  mapping: 'مرحله‌ی ساخت نقشه‌ی مفاهیم',
  questioning: 'مرحله‌ی طراحی سؤال‌ها',
  grading: 'مرحله‌ی بررسی پاسخ‌ها'
};

export type FailedViewProps = {
  projectId: string;
  assessment: Assessment;
  onUpdated: (assessment: Assessment, headers: Headers) => void;
};

export const FailedView = ({projectId, assessment, onUpdated}: FailedViewProps) => {
  const [confirmRestartOpen, setConfirmRestartOpen] = useState(false);

  const retryMutation = useRetryAssessment({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          onUpdated(res.data, res.headers);
        }
      }
    }
  });

  const restartMutation = useStartAssessment({
    mutation: {
      onSuccess: (res) => {
        if (res.status === 202) {
          setConfirmRestartOpen(false);
          onUpdated(res.data, res.headers);
        }
      }
    }
  });

  const actionError = retryMutation.error ?? restartMutation.error;
  const isBusy = retryMutation.isPending || restartMutation.isPending;

  return (
    <div className="mx-auto flex w-full max-w-xl flex-col lg:max-w-2xl gap-6">
      <Card className="flex flex-col items-start gap-5 p-6 sm:p-8">
        <div className="flex flex-wrap items-center gap-2.5">
          <span className="grid size-11 shrink-0 place-items-center rounded-2xl bg-red-100 text-danger">
            <AlertCircle className="size-5" />
          </span>
          <div className="flex flex-col gap-1">
            <h1 className="text-xl font-black tracking-tight text-ink">تعیین سطح متوقف شد</h1>
            {assessment.failedStage && (
              <Badge variant="danger" className="self-start">
                {FAILED_STAGE_LABEL[assessment.failedStage]}
              </Badge>
            )}
          </div>
        </div>

        <p className="text-base leading-relaxed text-ink">
          {assessment.error?.trim() ? (
            <BidiText>{assessment.error.trim()}</BidiText>
          ) : (
            'در اجرای این مرحله خطایی رخ داد. می‌توانی دوباره تلاش کنی.'
          )}
        </p>

        {actionError && (
          <div className="w-full rounded-2xl border border-danger/30 bg-red-50/70 p-4 text-sm text-danger">
            {actionError.status === 429 ? (
              <div className="flex flex-col items-start gap-2">
                <p>سهمیه‌ی رایگان امروزت تمام شده است. می‌توانی فردا ادامه دهی یا کلید شخصی وارد کنی.</p>
                <Link to="/settings/models" className="font-bold text-ink underline underline-offset-4">
                  تنظیمات مدل‌ها
                </Link>
              </div>
            ) : actionError.code === 'awaiting_agent' ? (
              <div className="flex flex-col items-start gap-2">
                <p>این کار منتظر مدل متصل از طریق MCP است.</p>
                <Link to="/settings/mcp" className="font-bold text-ink underline underline-offset-4">
                  اتصال MCP
                </Link>
              </div>
            ) : actionError.code === 'ai_not_configured' ? (
              <div className="flex flex-col items-start gap-2">
                <p>مدل قوی تنظیم نشده است. لطفاً در تنظیمات مدل‌ها یک کلید API اضافه کن.</p>
                <Link to="/settings/models" className="font-bold text-ink underline underline-offset-4">
                  تنظیمات مدل‌ها
                </Link>
              </div>
            ) : (
              <p>{actionError.message}</p>
            )}
          </div>
        )}

        <div className="flex w-full flex-wrap items-center gap-3 pt-1">
          <Button
            type="button"
            variant="primary"
            size="md"
            isDisabled={isBusy}
            onPress={() => retryMutation.mutate({projectId})}
          >
            <RefreshCw className="size-4" />
            {retryMutation.isPending ? 'در حال تلاش دوباره…' : 'تلاش دوباره'}
          </Button>

          <Button
            type="button"
            variant="outline"
            size="md"
            isDisabled={isBusy}
            onPress={() => setConfirmRestartOpen(true)}
          >
            <RotateCcw className="size-4" />
            شروع از اول
          </Button>
        </div>
      </Card>

      <Dialog
        isOpen={confirmRestartOpen}
        onOpenChange={setConfirmRestartOpen}
        title="تعیین سطح از اول شروع شود؟"
        description="نقشه‌ی مفاهیم و پاسخ‌های این نوبت پاک می‌شوند و تعیین سطح از مرحله‌ی اول دوباره ساخته می‌شود."
      >
        <div className="flex flex-wrap justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            isDisabled={restartMutation.isPending}
            onPress={() => setConfirmRestartOpen(false)}
          >
            انصراف
          </Button>
          <Button
            type="button"
            variant="accent"
            size="sm"
            isDisabled={restartMutation.isPending}
            onPress={() => restartMutation.mutate({projectId})}
          >
            {restartMutation.isPending ? 'در حال شروع…' : 'بله، شروع از اول'}
          </Button>
        </div>
      </Dialog>
    </div>
  );
};
