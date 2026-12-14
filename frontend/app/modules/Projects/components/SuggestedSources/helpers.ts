import type {SuggestedSourceKind} from '@API/Proxy/types';

export type SuggestedSourceKindMeta = {
  label: string;
  variant: 'accent' | 'neutral' | 'success';
};

export const SUGGESTED_SOURCE_KIND_META: Record<SuggestedSourceKind, SuggestedSourceKindMeta> = {
  docs: {label: 'مستندات', variant: 'accent'},
  guide: {label: 'راهنما', variant: 'success'},
  reference: {label: 'مرجع', variant: 'neutral'},
  article: {label: 'مقاله', variant: 'neutral'}
};

/**
 * Formats a source URL as a compact `domain + path` preview without protocol or trailing slash.
 */
export const formatSourceUrlPreview = (url: string, domain: string): string => {
  try {
    const parsed = new URL(url);
    const host = parsed.hostname.replace(/^www\./i, '') || domain;
    const rawPath = parsed.pathname === '/' ? '' : parsed.pathname.replace(/\/+$/, '');
    return `${host}${rawPath}`;
  } catch {
    return domain || url;
  }
};

/**
 * Normalizes an http(s) URL for deduplication comparisons (e.g. skipping a goal URL already added on project creation).
 */
export const normalizeHttpUrl = (value: string): string => {
  const trimmed = value.trim();
  if (!trimmed) return '';
  try {
    const parsed = new URL(trimmed);
    const host = parsed.hostname.toLowerCase();
    const port = parsed.port ? `:${parsed.port}` : '';
    const pathname = parsed.pathname.replace(/\/+$/, '') || '/';
    return `${parsed.protocol.toLowerCase()}//${host}${port}${pathname}${parsed.search}`;
  } catch {
    return trimmed.replace(/\/+$/, '').toLowerCase();
  }
};
