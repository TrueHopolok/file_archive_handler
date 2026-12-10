# Commands list

This file contains list of all commands.
It is used for planning, development and as a todo list.

### help

Lists all commands and their usage + examples.

### <archive> add <path>

`alias: insert`

Adds a file specified by the <path> into the archive.

### <archive> list

`alias: ls`

Lists all files in the archive.

EXTRA: can also add search from find to make traversal similar to file system e.g. `2026-10-12*`.

### <archive> find <name>

Finds and reports entry with <name> if it exists in the archive.

EXTRA: <name> becomes a <substr> that is used for search allowing also a `*` special symbol.

### <archive> extract <name> <output_path>

Finds and extracts entry with <name> if it exists in the archive.

EXTRA: updates similar to `find` cmd.

### <archive> delete <name>

`alias: remove`

Deletes entry with <name> from the archive.
