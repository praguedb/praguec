" Vim syntax file
" Language: Prague module file (prague.mod)
"
" A directive opens a line, alone or as `<directive> (` starting a block whose
" lines are its arguments. internal/mod/modfile.go is the parser.

if exists('b:current_syntax') | finish | endif

syn case match

syn keyword praguemodTodo      contained TODO FIXME XXX NOTE
syn match   praguemodComment   "//.*$" contains=praguemodTodo,@Spell

syn match   praguemodDirective "^\s*\zs\(module\|prague\|publish\|replace\|require\)\>"
syn match   praguemodNumber    "\<\d\+\>"
syn match   praguemodArrow     "=>"
syn match   praguemodOption    "\<generate=" nextgroup=praguemodMode
syn match   praguemodMode      contained "\(none\|used\|all\)\>"
syn match   praguemodVersion   "\<v\d\+\(\.\d\+\)\{0,2}\(-[0-9A-Za-z.-]\+\)\?\>"
syn match   praguemodVersion   "\<[0-9A-Za-z_.-]\+/v\d\+\(\.\d\+\)\{0,2}\(-[0-9A-Za-z.-]\+\)\?\>"
syn match   praguemodPath      "\<[a-z0-9.-]\+\.[a-z]\{2,}\(/[0-9A-Za-z_.~-]\+\)\+"
syn match   praguemodParen     "[()]"

hi def link praguemodTodo      Todo
hi def link praguemodComment   Comment
hi def link praguemodDirective Keyword
hi def link praguemodNumber    Number
hi def link praguemodArrow     Operator
hi def link praguemodOption    Identifier
hi def link praguemodMode      Constant
hi def link praguemodVersion   Number
hi def link praguemodPath      String
hi def link praguemodParen     Delimiter

let b:current_syntax = 'praguemod'
