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
