/** A ready-made goal the user can tap on the intake screen instead of typing. */
export type GoalExample = {
  /** Text placed into the goal box (sent as ProjectCreate.goal). May be a URL. */
  goal: string;
  /** Short chip label. */
  label: string;
  emoji: string;
  category: 'code' | 'language' | 'reading' | 'skill';
};
