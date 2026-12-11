package log

import (
	"testing"

	"github.com/admobile-open/go-cloud-adapter/cloud"
	clog "github.com/admobile-open/go-cloud-adapter/cloud/log"
)

func TestSqlFormat(t *testing.T) {
	sql := clog.Sql{
		Name:     "byLevel",
		Template: "select * from log where level = '%s' and code = %d",
	}

	got := sql.Format([]any{"ERROR", 500})
	want := "select * from log where level = 'ERROR' and code = 500"
	if got != want {
		t.Fatalf("sql format mismatch, want=%q got=%q", want, got)
	}
}

func TestSqlFormatWithoutFormats(t *testing.T) {
	tests := []struct {
		name     string
		template string
		want     string
	}{
		{
			name:     "取模运算符",
			template: "select * from log where __time__ - (__time__ % 300) > 0",
			want:     "select * from log where __time__ - (__time__ % 300) > 0",
		},
		{
			name:     "LIKE 百分号",
			template: "select * from log where path like '%/api/%'",
			want:     "select * from log where path like '%/api/%'",
		},
		{
			name:     "历史双百分号",
			template: "select * from log where path like '%%/api/%%'",
			want:     "select * from log where path like '%/api/%'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sql := clog.Sql{Template: tt.template}
			if got := sql.Format(nil); got != tt.want {
				t.Fatalf("sql format mismatch, want=%q got=%q", tt.want, got)
			}
		})
	}
}

func TestSqlFormatWithEscapedModuloAndFormats(t *testing.T) {
	sql := clog.Sql{
		Name:     "moduloByLevel",
		Template: "select * from log where __time__ - (__time__ %% 300) > 0 and level = '%s' and code = %d",
	}

	got := sql.Format([]any{"ERROR", 500})
	want := "select * from log where __time__ - (__time__ % 300) > 0 and level = 'ERROR' and code = 500"
	if got != want {
		t.Fatalf("sql format mismatch, want=%q got=%q", want, got)
	}
}

func TestBaseClientRegistAndFormatSql(t *testing.T) {
	base := &clog.BaseClient{
		Sqls: map[string]clog.Sql{},
	}

	err := base.RegistSql("q1", clog.Sql{
		Name:     "q1",
		Template: "select * from log where host = '%s'",
	})
	if err != nil {
		t.Fatalf("RegistSql error: %v", err)
	}

	got, ok := base.FormatSql("q1", []any{"api-01"})
	if !ok {
		t.Fatalf("FormatSql should return ok=true")
	}

	want := "select * from log where host = 'api-01'"
	if got != want {
		t.Fatalf("FormatSql mismatch, want=%q got=%q", want, got)
	}
}

func TestBaseClientFormatSqlNotFound(t *testing.T) {
	base := &clog.BaseClient{
		Sqls: map[string]clog.Sql{},
	}
	got, ok := base.FormatSql("missing", nil)
	if ok {
		t.Fatalf("FormatSql should return ok=false")
	}
	if got != "" {
		t.Fatalf("FormatSql should return empty string for missing sql, got=%q", got)
	}
}

func TestBaseClientWithLimit(t *testing.T) {
	base := &clog.BaseClient{}
	sql := "select * from log"

	withLimit := base.WithLimit(sql, 20, 100)
	if withLimit != "select * from log limit 20, 100" {
		t.Fatalf("WithLimit mismatch: %q", withLimit)
	}
	if got := base.WithLimit(sql, -1, 100); got != sql {
		t.Fatalf("WithLimit should skip invalid offset, got=%q", got)
	}
	if got := base.WithLimit(sql, 20, 0); got != sql {
		t.Fatalf("WithLimit should skip invalid limit, got=%q", got)
	}
}

func TestBaseClientWithOffsetLimit(t *testing.T) {
	base := &clog.BaseClient{}
	sql := "select * from log"

	withLimit := base.WithOffsetLimit(sql, 20, 100)
	if withLimit != "select * from log offset 20 limit 100" {
		t.Fatalf("WithOffsetLimit mismatch: %q", withLimit)
	}
	if got := base.WithOffsetLimit(sql, -1, 100); got != sql {
		t.Fatalf("WithOffsetLimit should skip invalid offset, got=%q", got)
	}
	if got := base.WithOffsetLimit(sql, 20, 0); got != sql {
		t.Fatalf("WithOffsetLimit should skip invalid limit, got=%q", got)
	}
}

func TestProviderHelpers(t *testing.T) {
	if !cloud.IsAliyunProvider("aliyun") {
		t.Fatalf("IsAliyunProvider should be case-insensitive")
	}
	if cloud.IsAliyunProvider("volc") {
		t.Fatalf("IsAliyunProvider should be false for volc")
	}
	if !cloud.IsVolcProvider("VoLc") {
		t.Fatalf("IsVolcProvider should be case-insensitive")
	}
	if cloud.IsVolcProvider("aliyun") {
		t.Fatalf("IsVolcProvider should be false for aliyun")
	}
}

func TestLogQueryStateExtraAndApply(t *testing.T) {
	state := clog.NewLogQueryState()

	extra := state.Extra()
	if offset, ok := extra["offset"].(int64); !ok || offset != 0 {
		t.Fatalf("LogQueryState should expose offset=0, extra=%+v", extra)
	}

	extra["offset"] = int64(25)
	extra["context"] = "next-context"
	extra["ignored"] = "value"
	state.Apply(extra)
	if state.Offset != 25 || state.Context != "next-context" {
		t.Fatalf("LogQueryState Apply mismatch: %+v", state)
	}

	nextExtra := state.Extra()
	if &extra == &nextExtra {
		t.Fatalf("LogQueryState Extra should return a new map")
	}
	if nextExtra["offset"] != int64(25) || nextExtra["context"] != "next-context" {
		t.Fatalf("LogQueryState Extra mismatch after Apply: %+v", nextExtra)
	}
}

func TestBuildLogQueryExtra(t *testing.T) {
	state := &clog.LogQueryState{
		Offset:  7,
		Context: "ctx",
	}
	options := &clog.LogQueryOptions{
		PowerSQL: true,
		Topic:    "topic-a",
	}

	extra := clog.BuildLogQueryExtra(state, options)
	if extra["offset"] != int64(7) || extra["context"] != "ctx" {
		t.Fatalf("state extra mismatch: %+v", extra)
	}
	if extra["power_sql"] != true || extra["topic"] != "topic-a" {
		t.Fatalf("query options mismatch: %+v", extra)
	}

	extra["offset"] = int64(100)
	nextExtra := clog.BuildLogQueryExtra(state, options)
	if nextExtra["offset"] != int64(7) {
		t.Fatalf("BuildLogQueryExtra should return a fresh map, got=%+v", nextExtra)
	}
}

func TestBuildLogSendExtra(t *testing.T) {
	callback := func(result any) {}
	extra := clog.BuildLogSendExtra(&clog.LogSendOptions{
		Topic:     "topic-a",
		ShardHash: "hash-a",
		Filename:  "file.log",
		Callback:  callback,
	})

	if extra["topic"] != "topic-a" || extra["shardHash"] != "hash-a" || extra["filename"] != "file.log" {
		t.Fatalf("send options mismatch: %+v", extra)
	}
	if extra["callback"] == nil {
		t.Fatalf("callback should be preserved")
	}
}

func TestLogClientTypedMethodsUseOptionsAndState(t *testing.T) {
	client := &mockLogClient{}
	state := &clog.LogQueryState{Offset: 10, Context: "ctx-1"}

	_, err := client.GetLogsWithOptions("read", []any{"a"}, 1, 2, 50, false, state, &clog.LogQueryOptions{PowerSQL: true})
	if err != nil {
		t.Fatalf("GetLogsWithOptions error: %v", err)
	}
	if state.Offset != 15 || state.Context != "ctx-next" {
		t.Fatalf("GetLogsWithOptions should apply write-back state, state=%+v", state)
	}
	if client.lastExtra["offset"] != int64(15) || client.lastExtra["context"] != "ctx-next" || client.lastExtra["power_sql"] != true {
		t.Fatalf("GetLogsWithOptions extra mismatch: %+v", client.lastExtra)
	}

	_, err = client.SelectLogsWithOptions("select", nil, 1, 2, 3, 4, &clog.LogQueryOptions{Topic: "topic-a"})
	if err != nil {
		t.Fatalf("SelectLogsWithOptions error: %v", err)
	}
	if client.lastExtra["topic"] != "topic-a" {
		t.Fatalf("SelectLogsWithOptions extra mismatch: %+v", client.lastExtra)
	}
}

func TestLogProducerTypedMethodsUseOptions(t *testing.T) {
	producer := &mockLogProducer{}
	err := producer.SendLogWithOptions(1, "source", map[string]string{"k": "v"}, &clog.LogSendOptions{
		Topic:     "topic-a",
		ShardHash: "hash-a",
		Filename:  "file.log",
	})
	if err != nil {
		t.Fatalf("SendLogWithOptions error: %v", err)
	}
	if producer.lastExtra["topic"] != "topic-a" || producer.lastExtra["shardHash"] != "hash-a" || producer.lastExtra["filename"] != "file.log" {
		t.Fatalf("SendLogWithOptions extra mismatch: %+v", producer.lastExtra)
	}
}

type mockLogClient struct {
	sqls      map[string]clog.Sql
	lastExtra map[string]any
}

func (m *mockLogClient) Provider() string { return "mock" }
func (m *mockLogClient) Project() string  { return "project" }
func (m *mockLogClient) Store() string    { return "store" }
func (m *mockLogClient) RegistSql(name string, sql clog.Sql) error {
	if m.sqls == nil {
		m.sqls = make(map[string]clog.Sql)
	}
	m.sqls[name] = sql
	return nil
}
func (m *mockLogClient) FormatSql(name string, formats []any) (string, bool) {
	sql, ok := m.sqls[name]
	if !ok {
		return "", false
	}
	return sql.Format(formats), true
}
func (m *mockLogClient) GetLogs(sqlName string, formats []any, st int64, et int64, limit int64, reverse bool, extra map[string]any) (*clog.LogsResult, error) {
	m.lastExtra = extra
	if extra != nil {
		extra["offset"] = extra["offset"].(int64) + 5
		extra["context"] = "ctx-next"
	}
	return &clog.LogsResult{Complete: true, Count: 1, Logs: []map[string]string{{"k": "v"}}}, nil
}
func (m *mockLogClient) SelectLogs(sqlName string, formats []any, st int64, et int64, offset int64, limit int64, extra map[string]any) (*clog.LogsResult, error) {
	m.lastExtra = extra
	return &clog.LogsResult{Complete: true, Count: 1, Logs: []map[string]string{{"k": "v"}}}, nil
}
func (m *mockLogClient) GetLogsWithOptions(sqlName string, formats []any, st int64, et int64, limit int64, reverse bool, state *clog.LogQueryState, options *clog.LogQueryOptions) (*clog.LogsResult, error) {
	extra := clog.BuildLogQueryExtra(state, options)
	result, err := m.GetLogs(sqlName, formats, st, et, limit, reverse, extra)
	state.Apply(extra)
	return result, err
}
func (m *mockLogClient) SelectLogsWithOptions(sqlName string, formats []any, st int64, et int64, offset int64, limit int64, options *clog.LogQueryOptions) (*clog.LogsResult, error) {
	return m.SelectLogs(sqlName, formats, st, et, offset, limit, clog.BuildLogQueryExtra(nil, options))
}

type mockLogProducer struct {
	lastExtra map[string]any
}

func (m *mockLogProducer) Provider() string { return "mock" }
func (m *mockLogProducer) Project() string  { return "project" }
func (m *mockLogProducer) Store() string    { return "store" }
func (m *mockLogProducer) Start()           {}
func (m *mockLogProducer) Close(ms int64)   {}
func (m *mockLogProducer) SendLog(ts int64, source string, content map[string]string, extra map[string]any) error {
	m.lastExtra = extra
	return nil
}
func (m *mockLogProducer) SendLogs(ts int64, source string, contents []map[string]string, extra map[string]any) error {
	m.lastExtra = extra
	return nil
}
func (m *mockLogProducer) SendLogWithOptions(ts int64, source string, content map[string]string, options *clog.LogSendOptions) error {
	return m.SendLog(ts, source, content, clog.BuildLogSendExtra(options))
}
func (m *mockLogProducer) SendLogsWithOptions(ts int64, source string, contents []map[string]string, options *clog.LogSendOptions) error {
	return m.SendLogs(ts, source, contents, clog.BuildLogSendExtra(options))
}
