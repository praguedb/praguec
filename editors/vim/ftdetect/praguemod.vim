" Vim. Neovim reads ftdetect/praguemod.lua instead.
if has('nvim') | finish | endif
" `set filetype`, not `setfiletype`: Vim already claims *.mod (modsim3,
" lprolog, modula2), and setfiletype never overrides it.
autocmd BufNewFile,BufRead prague.mod set filetype=praguemod
