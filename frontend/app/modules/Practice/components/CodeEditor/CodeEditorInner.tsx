import {autocompletion, closeBrackets, closeBracketsKeymap} from '@codemirror/autocomplete';
import {defaultKeymap, history, historyKeymap, indentWithTab} from '@codemirror/commands';
import {javascript} from '@codemirror/lang-javascript';
import {python} from '@codemirror/lang-python';
import {
  bracketMatching,
  HighlightStyle,
  indentOnInput,
  indentUnit,
  syntaxHighlighting
} from '@codemirror/language';
import {Compartment, EditorState, Prec, type Extension} from '@codemirror/state';
import {
  drawSelection,
  EditorView,
  highlightActiveLine,
  highlightActiveLineGutter,
  keymap,
  lineNumbers,
  placeholder as cmPlaceholder
} from '@codemirror/view';
import {tags as t} from '@lezer/highlight';
import {useEffect, useRef, useState} from 'react';
import {cn} from 'tailwind-variants';

import type {CodeLanguage} from '@API/Proxy/types';

export type CodeEditorProps = {
  value: string;
  language: CodeLanguage;
  onChange?: (value: string) => void;
  onRun?: () => void;
  readOnly?: boolean;
  placeholder?: string;
  minHeight?: string;
  maxHeight?: string;
  className?: string;
  ariaLabel?: string;
};

const MONO_FONT_STACK =
  "ui-monospace, SFMono-Regular, 'SF Mono', Menlo, Monaco, Consolas, 'Liberation Mono', monospace";

const lightHighlight = HighlightStyle.define([
  {tag: [t.keyword, t.modifier, t.operatorKeyword], color: '#b83b14', fontWeight: '600'},
  {tag: [t.controlKeyword, t.moduleKeyword], color: '#9d2c5e', fontWeight: '600'},
  {tag: [t.function(t.variableName), t.function(t.propertyName)], color: '#1b5e8a'},
  {tag: [t.string, t.special(t.string), t.regexp], color: '#0f766e'},
  {tag: [t.number, t.bool, t.null, t.atom], color: '#9a3412'},
  {tag: [t.typeName, t.className, t.namespace], color: '#6d28d9'},
  {tag: [t.propertyName, t.attributeName], color: '#1d4ed8'},
  {tag: [t.comment, t.lineComment, t.blockComment], color: '#7b7685', fontStyle: 'italic'},
  {tag: [t.operator, t.punctuation], color: '#5b5763'},
  {tag: t.invalid, color: '#c92a2a', textDecoration: 'underline'}
]);

const darkHighlight = HighlightStyle.define([
  {tag: [t.keyword, t.modifier, t.operatorKeyword], color: '#f59e6c', fontWeight: '600'},
  {tag: [t.controlKeyword, t.moduleKeyword], color: '#e879b9', fontWeight: '600'},
  {tag: [t.function(t.variableName), t.function(t.propertyName)], color: '#7dd3fc'},
  {tag: [t.string, t.special(t.string), t.regexp], color: '#6ee7b7'},
  {tag: [t.number, t.bool, t.null, t.atom], color: '#fbbf24'},
  {tag: [t.typeName, t.className, t.namespace], color: '#c4b5fd'},
  {tag: [t.propertyName, t.attributeName], color: '#93c5fd'},
  {tag: [t.comment, t.lineComment, t.blockComment], color: '#7e8699', fontStyle: 'italic'},
  {tag: [t.operator, t.punctuation], color: '#9ba2b0'},
  {tag: t.invalid, color: '#f87171', textDecoration: 'underline'}
]);

function buildThemeExtension(isDark: boolean, minHeight: string, maxHeight?: string): Extension {
  return [
    EditorView.theme(
      {
        '&': {
          backgroundColor: 'var(--color-surface)',
          color: 'var(--color-ink)',
          fontFamily: MONO_FONT_STACK,
          fontSize: '13.5px',
          lineHeight: '1.65',
          height: '100%'
        },
        '.cm-scroller': {
          fontFamily: MONO_FONT_STACK,
          overflow: 'auto',
          minHeight,
          ...(maxHeight ? {maxHeight} : {})
        },
        '.cm-content': {
          padding: '14px 0',
          caretColor: 'var(--color-accent)'
        },
        '.cm-line': {
          padding: '0 16px'
        },
        '.cm-gutters': {
          backgroundColor: 'var(--color-paper)',
          color: 'var(--color-ink-soft)',
          borderRight: '1px solid var(--color-line)',
          minWidth: '42px',
          userSelect: 'none'
        },
        '.cm-lineNumbers .cm-gutterElement': {
          padding: '0 10px 0 8px',
          fontSize: '12px',
          opacity: '0.75'
        },
        '.cm-activeLine': {
          backgroundColor: isDark ? 'rgba(255, 255, 255, 0.04)' : 'rgba(29, 27, 34, 0.03)'
        },
        '.cm-activeLineGutter': {
          backgroundColor: isDark ? 'rgba(255, 255, 255, 0.06)' : 'rgba(29, 27, 34, 0.05)',
          color: 'var(--color-ink)'
        },
        '.cm-cursor, .cm-dropCursor': {
          borderLeftColor: 'var(--color-accent)',
          borderLeftWidth: '2px'
        },
        '&.cm-focused .cm-selectionBackground, .cm-selectionBackground, ::selection': {
          backgroundColor: isDark ? 'rgba(242, 135, 73, 0.28)' : 'rgba(232, 89, 12, 0.18)'
        },
        '&.cm-focused': {
          outline: 'none'
        },
        '.cm-matchingBracket': {
          backgroundColor: 'var(--color-accent-soft)',
          outline: '1px solid var(--color-accent)'
        },
        '.cm-tooltip': {
          backgroundColor: 'var(--color-surface)',
          border: '1px solid var(--color-line)',
          borderRadius: '10px',
          color: 'var(--color-ink)'
        },
        '.cm-tooltip-autocomplete > ul > li[aria-selected]': {
          backgroundColor: 'var(--color-accent-soft)',
          color: 'var(--color-ink)'
        }
      },
      {dark: isDark}
    ),
    syntaxHighlighting(isDark ? darkHighlight : lightHighlight)
  ];
}

function getLanguageExtension(language: CodeLanguage): Extension {
  switch (language) {
    case 'python':
      return [python(), indentUnit.of('    ')];
    case 'typescript':
      return [javascript({typescript: true}), indentUnit.of('  ')];
    case 'javascript':
      return [javascript(), indentUnit.of('  ')];
  }
}

function readIsNightTheme(): boolean {
  if (typeof document === 'undefined') return false;
  return document.documentElement.getAttribute('data-theme') === 'night';
}

export default function CodeEditorInner({
  value,
  language,
  onChange,
  onRun,
  readOnly = false,
  placeholder,
  minHeight = '320px',
  maxHeight,
  className,
  ariaLabel = 'ویرایشگر کد'
}: CodeEditorProps) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const viewRef = useRef<EditorView | null>(null);
  const onChangeRef = useRef(onChange);
  const onRunRef = useRef(onRun);
  const isExternalSyncRef = useRef(false);

  const languageCompartmentRef = useRef(new Compartment());
  const themeCompartmentRef = useRef(new Compartment());
  const readOnlyCompartmentRef = useRef(new Compartment());

  const [isDark, setIsDark] = useState(readIsNightTheme);

  useEffect(() => {
    onChangeRef.current = onChange;
  }, [onChange]);

  useEffect(() => {
    onRunRef.current = onRun;
  }, [onRun]);

  useEffect(() => {
    if (typeof document === 'undefined') return;
    const observer = new MutationObserver(() => {
      setIsDark(readIsNightTheme());
    });
    observer.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['data-theme']
    });
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    const host = hostRef.current;
    if (!host) return;

    const extensions: Extension[] = [
      lineNumbers(),
      highlightActiveLineGutter(),
      highlightActiveLine(),
      history(),
      drawSelection(),
      indentOnInput(),
      bracketMatching(),
      closeBrackets(),
      autocompletion(),
      EditorView.contentAttributes.of({'aria-label': ariaLabel}),
      Prec.highest(
        keymap.of([
          {
            key: 'Mod-Enter',
            run: () => {
              if (onRunRef.current) {
                onRunRef.current();
                return true;
              }
              return false;
            }
          }
        ])
      ),
      keymap.of([...closeBracketsKeymap, ...defaultKeymap, ...historyKeymap, indentWithTab]),
      languageCompartmentRef.current.of(getLanguageExtension(language)),
      themeCompartmentRef.current.of(buildThemeExtension(isDark, minHeight, maxHeight)),
      readOnlyCompartmentRef.current.of([
        EditorState.readOnly.of(readOnly),
        EditorView.editable.of(!readOnly)
      ]),
      EditorView.updateListener.of((update) => {
        if (!update.docChanged || isExternalSyncRef.current) return;
        onChangeRef.current?.(update.state.doc.toString());
      })
    ];

    if (placeholder) {
      extensions.push(cmPlaceholder(placeholder));
    }

    const state = EditorState.create({doc: value, extensions});
    const view = new EditorView({state, parent: host});
    viewRef.current = view;

    return () => {
      view.destroy();
      viewRef.current = null;
    };
    // Mount once per editor instance; dynamic props reconfigure via compartments below.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    const current = view.state.doc.toString();
    if (current === value) return;
    isExternalSyncRef.current = true;
    view.dispatch({
      changes: {from: 0, to: current.length, insert: value}
    });
    isExternalSyncRef.current = false;
  }, [value]);

  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    view.dispatch({
      effects: languageCompartmentRef.current.reconfigure(getLanguageExtension(language))
    });
  }, [language]);

  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    view.dispatch({
      effects: themeCompartmentRef.current.reconfigure(buildThemeExtension(isDark, minHeight, maxHeight))
    });
  }, [isDark, minHeight, maxHeight]);

  useEffect(() => {
    const view = viewRef.current;
    if (!view) return;
    view.dispatch({
      effects: readOnlyCompartmentRef.current.reconfigure([
        EditorState.readOnly.of(readOnly),
        EditorView.editable.of(!readOnly)
      ])
    });
  }, [readOnly]);

  return (
    <div
      dir="ltr"
      className={cn(
        'overflow-hidden rounded-2xl border border-line bg-surface transition-colors focus-within:border-ink/45',
        className
      )}
    >
      <div ref={hostRef} className="h-full w-full" />
    </div>
  );
}
