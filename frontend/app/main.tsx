import {StrictMode} from 'react';
import {createRoot} from 'react-dom/client';
import {z} from 'zod';

import {applyStoredAppearance} from '@Reader/utils/themes';

import {Providers} from '@components/core/Providers';

import './app.css';

// Apply last-used theme & typography before first paint to prevent a theme flash.
applyStoredAppearance();

// Persian validation messages for every zod schema (including orval-generated ones).
z.config(z.locales.fa());

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <Providers />
  </StrictMode>
);
