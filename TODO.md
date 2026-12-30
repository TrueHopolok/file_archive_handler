High priority: None

Medium priority:

1. [FEAT] Update delta transformation to use 3 byte lookups
2. [FEAT] Add saving as RAW if compression performs poorly
3. [FEAT] Add execution without logs or with different log pathfing
4. [FEAT] Update used index in archive to better one
   - MixIndex (map + slice, based on a fact that only single operation may happen and requirement of full load) (problematic with current testing)
   - CompressedTrieIndex, though might be difficult

Low priority:

1. [FEAT] Add file type detection via magic bytes
2. [FEAT] Make huffman tree canonical?
3. [FEAT] Spread LZSS across write chunks
4. [FEAT] Add test coverage for CLI packages
5. [FEAT] Implement gui client with same functionality as cli
