" Vim syntax file
" Language: Prague schema (*.prague)
"
" Prague reserves no words: `key key = 1 (a, b);` is legal, and a field may be
" named `date` or `list`. Keywords are matched by the position they sit in,
" the way the parser reads them, not as a flat keyword list.

if exists('b:current_syntax') | finish | endif

syn case match

" Comments
syn keyword pragueTodo        contained TODO FIXME XXX NOTE
syn match   pragueDocComment  "///\(/\)\@!.*$" contains=pragueTodo,@Spell
syn match   pragueComment     "//\(/\(/\)\@!\)\@!.*$" contains=pragueTodo,@Spell
syn region  pragueDocComment  start="/\*\*\([*/]\)\@!" end="\*/" contains=pragueTodo,@Spell
syn region  pragueComment     start="/\*\(\*\([*/]\)\@!\)\@!" end="\*/" contains=pragueTodo,@Spell

" Literals
syn region  pragueString      start=+"+ skip=+\\.+ end=+"\|$+ contains=pragueEscape
syn match   pragueEscape      contained "\\."
syn match   pragueNumber      "\<\d\+\>"
syn match   pragueOperator    "\.\.\|?\|="

" File-level statements
syn match   pragueKeyword     "^\s*\zsrevision\ze\s\+\d"
syn match   pragueKeyword     "\<namespace\ze\s\+\h" nextgroup=pragueNamespace skipwhite
syn match   pragueNamespace   contained "\h[0-9A-Za-z_.]*"
syn match   pragueKeyword     "\<import\ze\s*\""

" Declarations: shape keyword, then the declared name
syn match   pragueStructure   "\<\(struct\|record\|table\|enum\|view\|union\|client\)\ze\s\+\h" nextgroup=pragueDeclName skipwhite
syn match   pragueStorage     "\<extern\ze\s\+\(struct\|record\)\>"
syn match   pragueDeclName    contained "\h\w*"
syn match   pragueKeyword     "\(\<\(view\|union\)\s\+\h\w*\s\+\)\@<=of\ze\s\+\h" nextgroup=pragueDeclName skipwhite

" Members
syn match   pragueKeyword     "^\s*\zsreserved\ze\s\+\d"
syn match   pragueKeyword     "^\s*\zsalias\ze\s\+\h"
syn match   pragueKeyword     "^\s*\zskey\ze\(\s\+as\s\)\@!\s\+\h\w*\s*\(?\|<\|(\|\s\h\|=\)"
syn match   pragueKeyword     "\h\w*\s\+\zsas\ze\s\+\h"
syn match   pragueBackend     "^\s*\zs\(cs\|go\|rust\)\ze\s\+\""
" A client's verbs: `consume Name;`, `produce Name;`, `consume, produce Name;`
syn match   pragueKeyword     "^\s*\zs\(consume\|produce\)\ze\s*\(,\|\s\h\)"
syn match   pragueKeyword     "\(\<\(consume\|produce\)\s*,\s*\)\@<=\(consume\|produce\)\ze\s\+\h"

" Types: a built-in only where a type can stand -- before `?`, `(`, `<`,
" `>`, `,`, or the member's name -- so a field called `date` stays a name.
syn match   pragueType        "\<\(u\=int\(8\|16\|32\|64\)\|string\|double\|bool\|uuid\|bytes\|raw\|timestamp\|date\|decimal\)\>\ze\s*\([?(>,;]\|\s\h\)"
syn match   pragueType        "\<\(list\|map\)\ze\s*<"
syn match   pragueEnumBase    "\(\<enum\s\+\h\w*\s*:\s*\)\@<=\h\w*"

" Annotations: `[cs: ...]` passes text through; unprefixed is prague's own set.
syn region  pragueAnnotation  matchgroup=pragueAnnotDelim start="\[" end="\]" contains=pragueAnnotName,pragueAnnotBackend,pragueString,pragueNumber,pragueAnnotNested
syn region  pragueAnnotNested contained transparent start="\[" end="\]" contains=pragueString,pragueAnnotNested
syn match   pragueAnnotBackend contained "\[\@1<=\s*\(cs\|go\|rust\)\s*:"
syn match   pragueAnnotName    contained "\[\@1<=\s*\(references\|header\|from_timestamp\|keep_case\|index\|unique\|topic\|names\|unlisted\|readonly\|array\|default\|bin\|intern\)\>"

hi def link pragueTodo         Todo
hi def link pragueComment      Comment
hi def link pragueDocComment   SpecialComment
hi def link pragueString       String
hi def link pragueEscape       SpecialChar
hi def link pragueNumber       Number
hi def link pragueOperator     Operator
hi def link pragueKeyword      Keyword
hi def link pragueNamespace    Identifier
hi def link pragueStructure    Structure
hi def link pragueStorage      StorageClass
hi def link pragueDeclName     Type
hi def link pragueType         Type
hi def link pragueEnumBase     Type
hi def link pragueBackend      PreProc
hi def link pragueAnnotDelim   PreProc
hi def link pragueAnnotBackend PreProc
hi def link pragueAnnotName    Macro

let b:current_syntax = 'prague'
