Medium priority:

1. Update core and/or cli to include auto-compact for big dead space percentage
2. Update used index in archive to better one
   - MixIndex (map + slice, based on a fact that only single operation may happen and requirement of full load)
   - CompressedTrieIndex, though might be difficult
3. Add testing and documentation

Low priority:

4. Add file type detection via magic bytes
5. Make huffman tree canonical?
6. Spread LZSS across write chunks
7. Update cli to include flags e.g. --compact or --fast
8. Implement gui client with same functionality as cli
