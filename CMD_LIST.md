# Commands list

This file contains list of all commands.
It is used for planning, development and as a todo list.

```
    add      adds given file into the archive
    compact  remove dead space from the archive
    create   creates a new empty archive
    delete   removes entry from the archive
    extract  extracts given entry into new file
    list     prints all entries in the archive
    search   searches entries that satisfy the query
    version  print FAH version
```

### add

aliases: [add insert]
usage: fah add <archive> <file>

Given the archive and file paths,
adds file as entry into the archive with given file name
as entry identifier.

Optional flags:
--name: specify under which name entry will be stored
--fast: skips compact operation (exclude --compact)
--compact: forces compact operation (exclude --fast)

For more info about compact operation use "fah help compact".

Insert into <archive> what <file>.

### compact

aliases: [compact pack]
usage: fah compact <archive>

Given the archive path compacts its contents by
removing all dead space from the archive.

Important to note, compact operation may happen automatically after
insertion and / or deletion operations if dead space rate grows beyond 50%.

This is made, so on average operations are fast, but sometimes to reduce required space,
they might require a bit of extra time.

### create

aliases: [create init]
usage: fah create <archive>

Given the archive path, create a new file.
Fills it with default metadata. For it it be used by the system later.

### delete

aliases: [delete remove rm]
usage: fah delete <archive> <name>

Given archive removes given entry from the archive.

Optional flags:
--fast: skips compact operation (exclude --compact)
--compact: forces compact operation (exclude --fast)

For more info about compact operation use "fah help compact".

Remove from <archive> entry under <name> name.

### extract

aliases: [extract get]
usage: fah extract <archive> <name> <file>

Given the archive and entry name extracts the file stored under that entry name.
The extracted file saved to the given file path.

Extract from <archive> what <name> to where <file>.

### list

aliases: [list all]
usage: fah list <archive>

Given archive prints all entries that exist in the archive.

### search

aliases: [search find]
usage: fah search <archive> <query>

Given archive and query, searches all entries in the archive,
that satisfy given query.

### version

aliases: [version ver]
usage: fah version

Version prints the version the executable has.
