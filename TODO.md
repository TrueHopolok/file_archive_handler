High priority:

1. Add file type param into compress function via file extension (or if it is index compressor)
2. Implement delta transformation

Medium priority:

3. Update used index in archive to better one
   - MixIndex (map + slice, based on a fact that only single operation may happen and requirement of full load)
   - CompressedTrieIndex
4. Add file type detection via magic bytes
5. Update core and/or cli to include auto-compact for big dead space percentage

Low priority:

6. Make huffman tree canonical?
7. Update cli to include flags e.g. --compact or --fast
8. Implement gui client with same functionality as cli
