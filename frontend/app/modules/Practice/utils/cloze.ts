/** Counts the number of `____` blanks in a quiz cloze prompt (minimum 1 as a safe fallback). */
export const countClozeBlanks = (prompt: string): number => {
  const matches = prompt.match(/_{3,}/g);
  return matches && matches.length > 0 ? matches.length : 1;
};
