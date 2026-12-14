import {BookOpen, Dumbbell, GraduationCap, MessageCircleQuestion, type LucideProps} from 'lucide-react';

import type {TaskKind} from '@API/Proxy/types';
import {TASK_KIND_META} from '@Plan/constants';
import type {TaskKindMeta} from '@Plan/types';

const ICON_BY_NAME: Record<TaskKindMeta['icon'], typeof BookOpen> = {
  BookOpen,
  GraduationCap,
  Dumbbell,
  MessageCircleQuestion
};

export type TaskKindIconProps = LucideProps & {
  kind: TaskKind;
};

export const TaskKindIcon = ({kind, ...props}: TaskKindIconProps) => {
  const iconName = TASK_KIND_META[kind]?.icon ?? 'BookOpen';
  const Icon = ICON_BY_NAME[iconName];
  return <Icon {...props} />;
};
