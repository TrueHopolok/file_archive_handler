# File Archive Handler

The main idea is to combine adaptive file compression with database indexing to create an archive system that allows efficient storage and retrieval of files.

The target audience consists primarily of office workers and programmers who need to store large amounts of data while maintaining quick access to individual files.

One example use case is a large corporation that stores years of reports, documents, and other data on its servers. Eventually, the amount of stored data may become too large, creating storage capacity problems. FAH aims to address this by providing efficient compression without sacrificing file accessibility.

## Compression Part

Since the intended users are expected to work with different types of files, adaptive compression will be the foundation of the project.

Instead of treating all files equally, compression strategies will take advantage of patterns specific to particular file formats.

For example, `.csv` files commonly contain commas as delimiters. A compression strategy designed specifically for CSV files could exploit this pattern to achieve better compression than a generic approach.

## Database Indexing Part

The second core component is an indexing system that maintains information about all files stored in the archive.

This allows users to retrieve individual files without scanning or decompressing the entire archive.

The index itself will also be stored in a compressed format to reduce its storage overhead. This introduces additional complexity but should help balance indexing costs with retrieval performance.

## Intended Usage

Initially, the system will provide only a CLI. A GUI may be developed later, but it is not part of the initial implementation.

All commands will use a single executable, named `fah` by default.
For list of all commands see [CMD_LIST.md](./CMD_LIST.md).

Usage example:

```sh
# create an archive named `arch.fah`
$ fah create arch.fah
Successfully created archive: test/arch.fah

# add file into the archive
$ fah add arch.fah input.bmp --name image
Successfully inserted new entry into archive.
 archive: arch.fah
 file: input.bmp
 entry: image

# list all entries in the archive
$ fah list arch.fah
Found 1 entries in the archive.
archive: arch.fah
entries:
 image
```
