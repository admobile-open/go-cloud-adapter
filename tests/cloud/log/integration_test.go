package log

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	clog "github.com/admobile-open/go-cloud-adapter/cloud/log"
	logaliyun "github.com/admobile-open/go-cloud-adapter/cloud/log/aliyun"
	logvolc "github.com/admobile-open/go-cloud-adapter/cloud/log/volc"
	"github.com/admobile-open/go-cloud-adapter/tests/cloud/config"
)

const (
	sqlReadByTraceID  = "read_by_trace_id"
	sqlCountByTraceID = "count_by_trace_id"
)

func requireRealLogIntegration(t *testing.T) {
	t.Helper()
	if os.Getenv("GO_CLOUD_ADAPTER_REAL_LOG_TEST") != "1" {
		t.Skip("set GO_CLOUD_ADAPTER_REAL_LOG_TEST=1 to run real cloud log integration tests")
	}
}

func requireLogConfig(t *testing.T, keys ...string) {
	t.Helper()
	missing := make([]string, 0)
	for _, key := range keys {
		if strings.TrimSpace(config.GetEnv(key)) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("missing test cloud config keys: %s", strings.Join(missing, ", "))
	}
}

func newAliyunLogClientFromConfig(t *testing.T) *logaliyun.Client {
	t.Helper()
	requireLogConfig(t,
		"sls_endpoint",
		"sls_key",
		"sls_secret",
		"sls_project",
		"sls_logstore",
	)
	return logaliyun.NewClient(&logaliyun.Config{
		Region:          config.GetEnv("sls_region"),
		Endpoint:        config.GetEnv("sls_endpoint"),
		AccessKeyId:     config.GetEnv("sls_key"),
		AccessKeySecret: config.GetEnv("sls_secret"),
	}, config.GetEnv("sls_project"), config.GetEnv("sls_logstore"))
}

func newVolcLogClientFromConfig(t *testing.T) *logvolc.Client {
	t.Helper()
	requireLogConfig(t,
		"tls_region",
		"tls_endpoint",
		"tls_key",
		"tls_secret",
		"tls_project",
		"tls_topic",
	)
	return logvolc.NewClient(&logvolc.Config{
		Region:          config.GetEnv("tls_region"),
		Endpoint:        normalizeHTTPEndpoint(config.GetEnv("tls_endpoint")),
		AccessKeyId:     config.GetEnv("tls_key"),
		AccessKeySecret: config.GetEnv("tls_secret"),
	}, config.GetEnv("tls_project"), config.GetEnv("tls_topic"))
}

func newAliyunLogProducerFromConfig(t *testing.T) *logaliyun.Producer {
	t.Helper()
	requireLogConfig(t,
		"sls_endpoint",
		"sls_key",
		"sls_secret",
		"sls_project",
		"sls_logstore",
	)
	producer, err := logaliyun.NewProducer(&logaliyun.Config{
		Region:          config.GetEnv("sls_region"),
		Endpoint:        config.GetEnv("sls_endpoint"),
		AccessKeyId:     config.GetEnv("sls_key"),
		AccessKeySecret: config.GetEnv("sls_secret"),
	}, "info", config.GetEnv("sls_project"), config.GetEnv("sls_logstore"))
	if err != nil {
		t.Fatalf("new aliyun log producer failed: %v", err)
	}
	return producer
}

func newVolcLogProducerFromConfig(t *testing.T) *logvolc.Producer {
	t.Helper()
	requireLogConfig(t,
		"tls_region",
		"tls_endpoint",
		"tls_key",
		"tls_secret",
		"tls_project",
		"tls_topic",
	)
	producer, err := logvolc.NewProducer(&logvolc.Config{
		Region:          config.GetEnv("tls_region"),
		Endpoint:        normalizeHTTPEndpoint(config.GetEnv("tls_endpoint")),
		AccessKeyId:     config.GetEnv("tls_key"),
		AccessKeySecret: config.GetEnv("tls_secret"),
	}, "info", config.GetEnv("tls_project"), config.GetEnv("tls_topic"))
	if err != nil {
		t.Fatalf("new volc log producer failed: %v", err)
	}
	return producer
}

func normalizeHTTPEndpoint(endpoint string) string {
	if strings.HasPrefix(endpoint, "http://") || strings.HasPrefix(endpoint, "https://") {
		return endpoint
	}
	return "https://" + endpoint
}

func registerTraceSQL(t *testing.T, client clog.Client, readTemplate string, countTemplate string) {
	t.Helper()
	if err := client.RegistSql(sqlReadByTraceID, clog.Sql{Name: sqlReadByTraceID, Template: readTemplate}); err != nil {
		t.Fatalf("register read sql failed: %v", err)
	}
	if err := client.RegistSql(sqlCountByTraceID, clog.Sql{Name: sqlCountByTraceID, Template: countTemplate}); err != nil {
		t.Fatalf("register count sql failed: %v", err)
	}
}

func waitForTraceLogs(t *testing.T, client clog.Client, traceID string, extra map[string]any) *clog.LogsResult {
	t.Helper()
	var lastErr error
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		result, err := client.GetLogs(sqlReadByTraceID, []any{traceID}, time.Now().Add(-10*time.Minute).Unix(), time.Now().Add(2*time.Minute).Unix(), 10, false, extra)
		if err == nil && result != nil && len(result.Logs) > 0 {
			return result
		}
		lastErr = err
		time.Sleep(5 * time.Second)
	}
	t.Fatalf("trace logs not found, trace_id=%s, last_err=%v", traceID, lastErr)
	return nil
}

func assertSelectLogsByTrace(t *testing.T, client clog.Client, traceID string) {
	t.Helper()
	result, err := client.SelectLogs(sqlCountByTraceID, []any{traceID}, time.Now().Add(-10*time.Minute).Unix(), time.Now().Add(2*time.Minute).Unix(), 0, 10, nil)
	if err != nil {
		t.Fatalf("SelectLogs failed: %v", err)
	}
	if result == nil || len(result.Logs) == 0 {
		t.Fatalf("SelectLogs should return count row, got=%+v", result)
	}
}

func TestAliyunLogRealWriteAndQuery(t *testing.T) {
	requireRealLogIntegration(t)
	traceID := fmt.Sprintf("aliyun-%d", time.Now().UnixNano())
	producer := newAliyunLogProducerFromConfig(t)
	producer.Start()
	defer producer.Close(5000)

	if err := producer.SendLog(time.Now().Unix(), "go-cloud-adapter-test", map[string]string{
		"trace_id": traceID,
		"provider": "aliyun",
		"message":  "single log",
	}, nil); err != nil {
		t.Fatalf("aliyun SendLog failed: %v", err)
	}
	if err := producer.SendLogs(time.Now().Unix(), "go-cloud-adapter-test", []map[string]string{
		{"trace_id": traceID, "provider": "aliyun", "message": "batch log 1"},
		{"trace_id": traceID, "provider": "aliyun", "message": "batch log 2"},
	}, nil); err != nil {
		t.Fatalf("aliyun SendLogs failed: %v", err)
	}

	client := newAliyunLogClientFromConfig(t)
	registerTraceSQL(t, client, "%q", "* | select count(1) as cnt where trace_id = '%s'")
	extra := map[string]any{"offset": int64(0)}
	result := waitForTraceLogs(t, client, traceID, extra)
	if result.Count == 0 {
		t.Fatalf("GetLogs should return count > 0, got=%+v", result)
	}
	if _, ok := extra["offset"].(int64); !ok {
		t.Fatalf("aliyun GetLogs should write back int64 offset, extra=%+v", extra)
	}
	assertSelectLogsByTrace(t, client, traceID)
}

func TestVolcLogRealWriteAndQuery(t *testing.T) {
	requireRealLogIntegration(t)
	traceID := fmt.Sprintf("volc-%d", time.Now().UnixNano())
	producer := newVolcLogProducerFromConfig(t)
	producer.Start()
	defer producer.Close(5000)

	if err := producer.SendLog(time.Now().Unix(), "go-cloud-adapter-test", map[string]string{
		"trace_id": traceID,
		"provider": "volc",
		"message":  "single log",
	}, nil); err != nil {
		t.Fatalf("volc SendLog failed: %v", err)
	}
	if err := producer.SendLogs(time.Now().Unix(), "go-cloud-adapter-test", []map[string]string{
		{"trace_id": traceID, "provider": "volc", "message": "batch log 1"},
		{"trace_id": traceID, "provider": "volc", "message": "batch log 2"},
	}, nil); err != nil {
		t.Fatalf("volc SendLogs failed: %v", err)
	}

	client := newVolcLogClientFromConfig(t)
	registerTraceSQL(t, client, "%q", "* | select count(*) as cnt where trace_id = '%s'")
	extra := map[string]any{}
	result := waitForTraceLogs(t, client, traceID, extra)
	if result.Count == 0 {
		t.Fatalf("GetLogs should return count > 0, got=%+v", result)
	}
	if _, ok := extra["context"].(string); !ok {
		t.Fatalf("volc GetLogs should write back string context, extra=%+v", extra)
	}
	assertSelectLogsByTrace(t, client, traceID)
}
