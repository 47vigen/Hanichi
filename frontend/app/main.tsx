import {StrictMode} from 'react';
import {createRoot} from 'react-dom/client';
import {z} from 'zod';

import {Providers} from '@components/core/Providers';

import './app.css';

// Persian validation messages for every zod schema (including orval-generated ones).
z.config(z.locales.fa());

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <Providers />
  </StrictMode>
);
