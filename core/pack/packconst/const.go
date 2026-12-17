package packconst

const (
	MaxMoveChunkSize      = 256 * 1024 // 256 KB
	MaxTransformChunkSize = 64 * 1024  // 64 KB

	HeaderSize = 1

	TransformRaw      byte = 0x00
	TransformCompress byte = 0x01
)
