import {StrictMode} from 'react';
import {createRoot} from 'react-dom/client';
import {z} from 'zod';

import {applyStoredAppearance} from '@Reader/utils/themes';

import {Providers} from '@components/core/Providers';

import './app.css';

// The app was renamed from «هنی‌چیشی» to «هنی‌چی»: carry saved browser settings over to the new keys once.
try {
  for (const key of Object.keys(localStorage)) {
    if (!key.startsWith('hanichishi:')) continue;
    const next = `hanichi:${key.slice('hanichishi:'.length)}`;
    if (localStorage.getItem(next) === null) localStorage.setItem(next, localStorage.getItem(key) ?? '');
    localStorage.removeItem(key);
  }
} catch {
  // Storage can be unavailable (private mode); nothing to migrate then.
}

// Apply last-used theme & typography before first paint to prevent a theme flash.
applyStoredAppearance();

// Persian validation messages for every zod schema (including orval-generated ones).
z.config(z.locales.fa());

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <Providers />
  </StrictMode>
);
