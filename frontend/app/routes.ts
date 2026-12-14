import {index, layout, rootRoute, route} from '@tanstack/virtual-file-routes';

/**
 * Explicit route config (like react-router's routes.ts): every route points at a module's Page/Layout.
 * Paths below are relative to app/. The Vite plugin turns this into routeTree.gen.ts.
 */
export const routes = rootRoute('root.tsx', [
  /* ------------------------------ Auth Layout ------------------------------ */
  layout('auth', 'modules/Login/Layout.tsx', [
    route('/login', 'modules/Login/Page.tsx'),
    route('/register', 'modules/Login/modules/Register/Page.tsx')
  ]),

  /* ----------------------------- Public Routes ----------------------------- */
  route('/u/$handle', 'modules/PublicProfile/Page.tsx'),
  route('/invites/$token', 'modules/Teams/modules/Invite/Page.tsx'),

  /* ---------------------------- Protected Layout --------------------------- */
  layout('protected', 'modules/Layouts/modules/Protected/Layout.tsx', [
    layout('focus', 'modules/Layouts/modules/Focus/Layout.tsx', [
      route('/onboarding', 'modules/Onboarding/Page.tsx'),
      route('/projects/$projectId/documents/$documentId', 'modules/Reader/Page.tsx'),
      route('/projects/$projectId/assessment', 'modules/Assessment/Page.tsx'),
      route('/tasks/$taskId', 'modules/Plan/modules/Task/Page.tsx'),
      route('/review', 'modules/Practice/modules/Review/Page.tsx'),
      route('/projects/$projectId/quiz', 'modules/Practice/modules/Quiz/Page.tsx'),
      route('/exercises/$exerciseId', 'modules/Practice/modules/Exercise/Page.tsx')
    ]),
    layout('page', 'modules/Layouts/modules/Page/Layout.tsx', [
      index('modules/Home/Page.tsx'),
      route('/progress', 'modules/Progress/Page.tsx'),
      route('/memory', 'modules/Learner/Page.tsx'),
      route('/groups', 'modules/Groups/Page.tsx'),
      route('/groups/$teamId', 'modules/Groups/modules/Detail/Page.tsx'),
      route('/chat', 'modules/Chat/Page.tsx'),
      route('/chat/$conversationId', 'modules/Chat/modules/Thread/Page.tsx'),
      route('/teams', 'modules/Teams/Page.tsx'),
      route('/teams/$teamId', 'modules/Teams/modules/Detail/Page.tsx'),
      route('/teams/$teamId/projects/$teamProjectId', 'modules/Teams/modules/ProjectProgress/Page.tsx'),
      route('/projects/new', 'modules/Projects/modules/New/Page.tsx'),
      route('/projects/$projectId', 'modules/Projects/modules/Detail/Page.tsx'),
      route('/projects/$projectId/reviews/$reviewId', 'modules/Learner/modules/Review/Page.tsx'),
      route('/projects/$projectId/cards', 'modules/Practice/modules/Cards/Page.tsx'),
      route('/projects/$projectId/exercises', 'modules/Practice/modules/Exercises/Page.tsx'),
      route('/profile', 'modules/Profile/Page.tsx'),
      route('/settings', 'modules/Settings/Page.tsx'),
      route('/settings/models', 'modules/Settings/modules/Models/Page.tsx'),
      route('/settings/voice', 'modules/Settings/modules/Voice/Page.tsx'),
      route('/settings/profile', 'modules/Settings/modules/Profile/Page.tsx'),
      route('/settings/mcp', 'modules/Settings/modules/Mcp/Page.tsx')
    ])
  ])
]);
