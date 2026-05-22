import React from 'react';
import hljs from 'highlight.js/lib/core';
import rust from 'highlight.js/lib/languages/rust';

const KEYWORDS = [
  'note', 'say', 'ask', 'set', 'to', 'let', 'be', 'keep', 'as', 'if', 'then', 'else',
  'otherwise', 'finish', 'end', 'how', 'give', 'back', 'return', 'execute', 'with', 'using',
  'do', 'in', 'the', 'background', 'wait', 'for', 'fetch', 'from', 'into', 'is', 'equal',
  'attempt', 'on', 'error', 'verify', 'that', 'ensure', 'json', 'parsed', 'plus', 'times',
  'minus', 'divided', 'by', 'what', 'remains', 'greater', 'less', 'than', 'an', 'object',
  'where', 'and', 'a', 'list', 'containing', 'item', 'not', 'repeat', 'while', 'increase',
  'decrease', 'pause', 'seconds', 'nothing'
];

hljs.registerLanguage('rust', rust);

hljs.registerLanguage('layman', () => ({
  name: 'Layman',
  keywords: {
    keyword: KEYWORDS.join(' '),
  },
  contains: [
    {
      className: 'comment',
      begin: 'note:',
      end: '$',
    },
    {
      className: 'string',
      begin: '"',
      end: '"',
      contains: [hljs.BACKSLASH_ESCAPE]
    },
    {
      className: 'number',
      begin: '\\\\b\\\\d+(\\\\.\\\\d+)?\\\\b',
    }
  ]
}));

export function highlightCode(code: string, language: 'layman' | 'rust' = 'layman') {
  const result = hljs.highlight(code, { language });
  return <span className={"highlight-" + language} dangerouslySetInnerHTML={{ __html: result.value }} />;
}
