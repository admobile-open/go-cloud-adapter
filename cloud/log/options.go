package log

type LogQueryState struct {
	Offset  int64
	Context string
}

type LogQueryOptions struct {
	PowerSQL bool
	Topic    string
}

type LogSendOptions struct {
	Topic     string
	ShardHash string
	Filename  string
	Callback  any
}

func NewLogQueryState() *LogQueryState {
	return &LogQueryState{}
}

func (s *LogQueryState) Extra() map[string]any {
	extra := make(map[string]any)
	if s == nil {
		return extra
	}

	extra["offset"] = s.Offset
	if s.Context != "" {
		extra["context"] = s.Context
	}
	return extra
}

func (s *LogQueryState) Apply(extra map[string]any) {
	if s == nil || extra == nil {
		return
	}

	if offset, ok := extra["offset"].(int64); ok {
		s.Offset = offset
	}
	if context, ok := extra["context"].(string); ok {
		s.Context = context
	}
}

func BuildLogQueryExtra(state *LogQueryState, options *LogQueryOptions) map[string]any {
	extra := make(map[string]any)
	if options != nil {
		if options.PowerSQL {
			extra["power_sql"] = options.PowerSQL
		}
		if options.Topic != "" {
			extra["topic"] = options.Topic
		}
	}

	for k, v := range state.Extra() {
		extra[k] = v
	}
	return extra
}

func BuildLogSendExtra(options *LogSendOptions) map[string]any {
	extra := make(map[string]any)
	if options == nil {
		return extra
	}

	if options.Topic != "" {
		extra["topic"] = options.Topic
	}
	if options.ShardHash != "" {
		extra["shardHash"] = options.ShardHash
	}
	if options.Filename != "" {
		extra["filename"] = options.Filename
	}
	if options.Callback != nil {
		extra["callback"] = options.Callback
	}
	return extra
}
