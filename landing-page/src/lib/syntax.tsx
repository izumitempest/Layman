import React from 'react';
import hljs from 'highlight.js/lib/core';
import rust from 'highlight.js/lib/languages/rust';

const KEYWORDS = [
  'let', 'be', 'keep', 'as', 'if', 'then', 'else', 'end', 'return', 'say', 'to', 'using',
  'do', 'in', 'the', 'background', 'wait', 'for', 'fetch', 'from', 'with', 'into', 'is',
  'equal', 'attempt', 'on', 'error', 'verify', 'that', 'ensure', 'json', 'parsed', 'plus',
  'times', 'minus', 'divided', 'by', 'what', 'remains', 'greater', 'less', 'than', 'an',
  'object', 'where', 'and', 'a', 'list', 'containing', 'item', 'not'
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
