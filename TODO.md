High priority:

1. Update cli to include flags e.g. --compact or --fast
2. Add testing

Medium priority:

1. Update used index in archive to better one
   - MixIndex (map + slice, based on a fact that only single operation may happen and requirement of full load)
   - CompressedTrieIndex, though might be difficult

Low priority:

1. Add file type detection via magic bytes
2. Make huffman tree canonical?
3. Spread LZSS across write chunks
4. Implement gui client with same functionality as cli
