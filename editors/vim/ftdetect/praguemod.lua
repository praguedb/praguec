-- Neovim: a filename match outranks the *.mod extension rule that would
-- otherwise read prague.mod as modsim3.
vim.filetype.add({ filename = { ["prague.mod"] = "praguemod" } })
