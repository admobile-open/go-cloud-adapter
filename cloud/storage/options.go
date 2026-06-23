package storage

type ObjectOptions struct {
	ACL          string
	StorageClass string
}

type MultipartOptions struct {
	ACL            string
	StorageClass   string
	CheckpointDir  string
	CheckpointFile string
}

type AppendObjectState struct {
	HashCrc64Ecma uint64
}

func NewAppendObjectState() *AppendObjectState {
	return &AppendObjectState{}
}

func (s *AppendObjectState) Extra() map[string]any {
	extra := make(map[string]any)
	if s == nil {
		return extra
	}

	if s.HashCrc64Ecma > 0 {
		extra["hashCrc64Ecma"] = s.HashCrc64Ecma
	}
	return extra
}

func (s *AppendObjectState) Apply(extra map[string]any) {
	if s == nil || extra == nil {
		return
	}

	if hashCrc64Ecma, ok := extra["hashCrc64Ecma"].(uint64); ok {
		s.HashCrc64Ecma = hashCrc64Ecma
	}
}

func BuildObjectExtra(options *ObjectOptions) map[string]any {
	extra := make(map[string]any)
	if options == nil {
		return extra
	}

	if options.ACL != "" {
		extra["acl"] = options.ACL
	}
	if options.StorageClass != "" {
		extra["storageClass"] = options.StorageClass
	}
	return extra
}

func BuildMultipartExtra(options *MultipartOptions) map[string]any {
	extra := make(map[string]any)
	if options == nil {
		return extra
	}

	if options.ACL != "" {
		extra["acl"] = options.ACL
	}
	if options.StorageClass != "" {
		extra["storageClass"] = options.StorageClass
	}
	if options.CheckpointDir != "" {
		extra["checkpointDir"] = options.CheckpointDir
	}
	if options.CheckpointFile != "" {
		extra["checkpointFile"] = options.CheckpointFile
	}
	return extra
}

func BuildAppendObjectExtra(state *AppendObjectState, options *ObjectOptions) map[string]any {
	extra := BuildObjectExtra(options)
	for k, v := range state.Extra() {
		extra[k] = v
	}
	return extra
}
