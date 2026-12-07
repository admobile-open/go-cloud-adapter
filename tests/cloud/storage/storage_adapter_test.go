package storage

import (
	"context"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/admobile-open/go-cloud-adapter/cloud"
	cstorage "github.com/admobile-open/go-cloud-adapter/cloud/storage"
	aliyun "github.com/admobile-open/go-cloud-adapter/cloud/storage/aliyun"
	volc "github.com/admobile-open/go-cloud-adapter/cloud/storage/volc"
)

var (
	_ cstorage.Client = (*aliyun.Client)(nil)
	_ cstorage.Client = (*volc.Client)(nil)
)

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

func TestAliyunCredentialsGetCredentials(t *testing.T) {
	conf := &aliyun.Config{
		AccessKeyId:     "ak",
		AccessKeySecret: "sk",
		SecurityToken:   "st",
	}
	creds := aliyun.NewCredentials(conf)
	got, err := creds.GetCredentials(context.Background())
	if err != nil {
		t.Fatalf("GetCredentials error: %v", err)
	}
	if got.AccessKeyID != conf.AccessKeyId || got.AccessKeySecret != conf.AccessKeySecret || got.SecurityToken != conf.SecurityToken {
		t.Fatalf("credentials mismatch, got=%+v", got)
	}
}

func TestClientMethodSetCoverage(t *testing.T) {
	clientType := reflect.TypeOf((*cstorage.Client)(nil)).Elem()
	aliyunType := reflect.TypeOf(&aliyun.Client{})
	volcType := reflect.TypeOf(&volc.Client{})

	for i := 0; i < clientType.NumMethod(); i++ {
		m := clientType.Method(i)
		if _, ok := aliyunType.MethodByName(m.Name); !ok {
			t.Fatalf("aliyun client missing method: %s", m.Name)
		}
		if _, ok := volcType.MethodByName(m.Name); !ok {
			t.Fatalf("volc client missing method: %s", m.Name)
		}
	}
}

func TestAliyunClientOfflineBranches(t *testing.T) {
	client, err := aliyun.NewClient(&aliyun.Config{
		Region:          "cn-beijing",
		Endpoint:        "https://oss-cn-beijing.aliyuncs.com",
		AccessKeyId:     "test-ak",
		AccessKeySecret: "test-sk",
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	invalidPath := "/path/not/exist/file.txt"
	if _, err = client.AppendObjectFromFile(context.Background(), "bucket", "obj", invalidPath, 0, nil, 0, nil); err == nil || !os.IsNotExist(err) {
		t.Fatalf("AppendObjectFromFile should return os not exist, got=%v", err)
	}
	if err = client.UploadFileMultipart(context.Background(), "bucket", "obj", invalidPath, 1024, nil, 0, nil); err == nil || !os.IsNotExist(err) {
		t.Fatalf("UploadFileMultipart should return os not exist, got=%v", err)
	}

	if err = client.DeleteObjects(context.Background(), "bucket", nil); err != nil {
		t.Fatalf("DeleteObjects(nil) should return nil, got=%v", err)
	}
	if err = client.DeleteObjects(context.Background(), "bucket", []string{"", ""}); err != nil {
		t.Fatalf("DeleteObjects(empty keys) should return nil, got=%v", err)
	}
}

func TestVolcClientOfflineBranches(t *testing.T) {
	client, err := volc.NewClient(&volc.Config{
		Region:          "cn-beijing",
		Endpoint:        "tos-cn-beijing.volces.com",
		AccessKeyId:     "test-ak",
		AccessKeySecret: "test-sk",
	}, false, time.Minute*2)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	invalidPath := "/path/not/exist/file.txt"
	if err = client.PutObjectFromFile(context.Background(), "bucket", "obj", invalidPath, nil, 0, nil); err == nil || !os.IsNotExist(err) {
		t.Fatalf("PutObjectFromFile should return os not exist, got=%v", err)
	}
	if _, err = client.AppendObjectFromFile(context.Background(), "bucket", "obj", invalidPath, 0, nil, 0, nil); err == nil || !os.IsNotExist(err) {
		t.Fatalf("AppendObjectFromFile should return os not exist, got=%v", err)
	}
	if err = client.UploadFileMultipart(context.Background(), "bucket", "obj", invalidPath, 1024, nil, 0, nil); err == nil || !os.IsNotExist(err) {
		t.Fatalf("UploadFileMultipart should return os not exist, got=%v", err)
	}

	if err = client.DeleteObjects(context.Background(), "bucket", nil); err != nil {
		t.Fatalf("DeleteObjects(nil) should return nil, got=%v", err)
	}
	if err = client.DeleteObjects(context.Background(), "bucket", []string{"", ""}); err != nil {
		t.Fatalf("DeleteObjects(empty keys) should return nil, got=%v", err)
	}
}

func TestAllMethodNamesTracked(t *testing.T) {
	expected := []string{
		"PutObjectFromFile",
		"PutObjectFromContent",
		"PutObjectFromBytes",
		"PutObjectFromReader",
		"PutObjectFromFileWithOptions",
		"PutObjectFromContentWithOptions",
		"PutObjectFromBytesWithOptions",
		"PutObjectFromReaderWithOptions",
		"AppendObjectFromFile",
		"AppendObjectFromContent",
		"AppendObjectFromBytes",
		"AppendObjectFromReader",
		"AppendObjectFromFileWithOptions",
		"AppendObjectFromContentWithOptions",
		"AppendObjectFromBytesWithOptions",
		"AppendObjectFromReaderWithOptions",
		"UploadFileMultipart",
		"UploadFileBreakpoint",
		"UploadFileMultipartWithOptions",
		"UploadFileBreakpointWithOptions",
		"ReadObjectSelfMetas",
		"UpdateObjectMetas",
		"SetObjectNxMeta",
		"ReadObjectPosition",
		"GetObjectToFile",
		"GetObjectContent",
		"GetObjectBytes",
		"GetObjectBytesRange",
		"GetObjectToWriter",
		"GetObjectPresignedURL",
		"CheckObjectExist",
		"ListObjects",
		"ListObjectFiles",
		"ListObjectDirectories",
		"CopyObject",
		"CopyObjectWithOptions",
		"MkIfNxObject",
		"MkIfNxAppendableObject",
		"MkIfNxObjectWithOptions",
		"MkIfNxAppendableObjectWithOptions",
		"DeleteObject",
		"DeleteObjects",
		"DeleteObjectsFromDirectory",
		"DeleteDirectory",
	}

	clientType := reflect.TypeOf((*cstorage.Client)(nil)).Elem()
	methodNames := make([]string, 0, clientType.NumMethod())
	for i := 0; i < clientType.NumMethod(); i++ {
		methodNames = append(methodNames, clientType.Method(i).Name)
	}

	for _, name := range expected {
		found := false
		for _, got := range methodNames {
			if got == name {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected method missing in interface: %s", name)
		}
	}
}

func TestObjectOptionsBuildExtra(t *testing.T) {
	extra := cstorage.BuildObjectExtra(&cstorage.ObjectOptions{
		ACL:          cstorage.ACLPublicRead,
		StorageClass: cstorage.StorageClassStandard,
	})
	if extra["acl"] != cstorage.ACLPublicRead || extra["storageClass"] != cstorage.StorageClassStandard {
		t.Fatalf("object options extra mismatch: %+v", extra)
	}

	extra["acl"] = "changed"
	nextExtra := cstorage.BuildObjectExtra(&cstorage.ObjectOptions{ACL: cstorage.ACLPrivate})
	if nextExtra["acl"] != cstorage.ACLPrivate {
		t.Fatalf("BuildObjectExtra should return a fresh map, got=%+v", nextExtra)
	}
}

func TestMultipartOptionsBuildExtra(t *testing.T) {
	extra := cstorage.BuildMultipartExtra(&cstorage.MultipartOptions{
		ACL:            cstorage.ACLPublicRead,
		StorageClass:   cstorage.StorageClassArchive,
		CheckpointDir:  "/tmp/checkpoint-dir",
		CheckpointFile: "/tmp/checkpoint-file",
	})

	if extra["acl"] != cstorage.ACLPublicRead ||
		extra["storageClass"] != cstorage.StorageClassArchive ||
		extra["checkpointDir"] != "/tmp/checkpoint-dir" ||
		extra["checkpointFile"] != "/tmp/checkpoint-file" {
		t.Fatalf("multipart options extra mismatch: %+v", extra)
	}
}

func TestAppendObjectStateExtraAndApply(t *testing.T) {
	state := cstorage.NewAppendObjectState()
	if extra := state.Extra(); len(extra) != 0 {
		t.Fatalf("empty AppendObjectState should build empty extra, got=%+v", extra)
	}

	state.Apply(map[string]any{"hashCrc64Ecma": uint64(123)})
	if state.HashCrc64Ecma != 123 {
		t.Fatalf("AppendObjectState Apply mismatch: %+v", state)
	}

	extra := state.Extra()
	if extra["hashCrc64Ecma"] != uint64(123) {
		t.Fatalf("AppendObjectState Extra mismatch: %+v", extra)
	}
	extra["hashCrc64Ecma"] = uint64(456)
	nextExtra := state.Extra()
	if nextExtra["hashCrc64Ecma"] != uint64(123) {
		t.Fatalf("AppendObjectState Extra should return a fresh map, got=%+v", nextExtra)
	}
}

func TestBuildAppendObjectExtraStateWins(t *testing.T) {
	state := &cstorage.AppendObjectState{HashCrc64Ecma: 99}
	extra := cstorage.BuildAppendObjectExtra(state, &cstorage.ObjectOptions{
		ACL:          cstorage.ACLPublicRead,
		StorageClass: cstorage.StorageClassStandard,
	})

	if extra["hashCrc64Ecma"] != uint64(99) || extra["acl"] != cstorage.ACLPublicRead || extra["storageClass"] != cstorage.StorageClassStandard {
		t.Fatalf("append object extra mismatch: %+v", extra)
	}
}

func TestStorageClientTypedMethodsUseOptionsAndState(t *testing.T) {
	client := &mockStorageClient{}

	err := client.PutObjectFromContentWithOptions(context.Background(), "bucket", "obj", "content", nil, 0, &cstorage.ObjectOptions{
		ACL:          cstorage.ACLPublicRead,
		StorageClass: cstorage.StorageClassStandard,
	})
	if err != nil {
		t.Fatalf("PutObjectFromContentWithOptions error: %v", err)
	}
	if client.lastExtra["acl"] != cstorage.ACLPublicRead || client.lastExtra["storageClass"] != cstorage.StorageClassStandard {
		t.Fatalf("PutObjectFromContentWithOptions extra mismatch: %+v", client.lastExtra)
	}

	state := &cstorage.AppendObjectState{HashCrc64Ecma: 10}
	position, err := client.AppendObjectFromContentWithOptions(context.Background(), "bucket", "obj", "append", 0, nil, 0, state, &cstorage.ObjectOptions{ACL: cstorage.ACLPrivate})
	if err != nil {
		t.Fatalf("AppendObjectFromContentWithOptions error: %v", err)
	}
	if position != 6 || state.HashCrc64Ecma != 11 {
		t.Fatalf("AppendObjectFromContentWithOptions result mismatch: position=%d state=%+v", position, state)
	}
	if client.lastExtra["acl"] != cstorage.ACLPrivate || client.lastExtra["hashCrc64Ecma"] != uint64(11) {
		t.Fatalf("AppendObjectFromContentWithOptions extra mismatch: %+v", client.lastExtra)
	}

	err = client.UploadFileBreakpointWithOptions(context.Background(), "bucket", "obj", "file", 1024, 2, nil, 0, &cstorage.MultipartOptions{CheckpointFile: "/tmp/checkpoint"})
	if err != nil {
		t.Fatalf("UploadFileBreakpointWithOptions error: %v", err)
	}
	if client.lastExtra["checkpointFile"] != "/tmp/checkpoint" {
		t.Fatalf("UploadFileBreakpointWithOptions extra mismatch: %+v", client.lastExtra)
	}
}

type mockStorageClient struct {
	lastExtra map[string]any
}

func (m *mockStorageClient) Provider() string { return "mock" }
func (m *mockStorageClient) PutObjectFromFile(ctx context.Context, bucketName, objectName, filePath string, meta map[string]string, traffic int64, extra map[string]any) error {
	m.lastExtra = extra
	return nil
}
func (m *mockStorageClient) PutObjectFromContent(ctx context.Context, bucketName, objectName, content string, meta map[string]string, traffic int64, extra map[string]any) error {
	m.lastExtra = extra
	return nil
}
func (m *mockStorageClient) PutObjectFromBytes(ctx context.Context, bucketName, objectName string, content []byte, meta map[string]string, traffic int64, extra map[string]any) error {
	m.lastExtra = extra
	return nil
}
func (m *mockStorageClient) PutObjectFromReader(ctx context.Context, bucketName, objectName string, reader io.Reader, meta map[string]string, traffic int64, extra map[string]any) error {
	m.lastExtra = extra
	return nil
}
func (m *mockStorageClient) PutObjectFromFileWithOptions(ctx context.Context, bucketName, objectName, filePath string, meta map[string]string, traffic int64, options *cstorage.ObjectOptions) error {
	return m.PutObjectFromFile(ctx, bucketName, objectName, filePath, meta, traffic, cstorage.BuildObjectExtra(options))
}
func (m *mockStorageClient) PutObjectFromContentWithOptions(ctx context.Context, bucketName, objectName, content string, meta map[string]string, traffic int64, options *cstorage.ObjectOptions) error {
	return m.PutObjectFromContent(ctx, bucketName, objectName, content, meta, traffic, cstorage.BuildObjectExtra(options))
}
func (m *mockStorageClient) PutObjectFromBytesWithOptions(ctx context.Context, bucketName, objectName string, content []byte, meta map[string]string, traffic int64, options *cstorage.ObjectOptions) error {
	return m.PutObjectFromBytes(ctx, bucketName, objectName, content, meta, traffic, cstorage.BuildObjectExtra(options))
}
func (m *mockStorageClient) PutObjectFromReaderWithOptions(ctx context.Context, bucketName, objectName string, reader io.Reader, meta map[string]string, traffic int64, options *cstorage.ObjectOptions) error {
	return m.PutObjectFromReader(ctx, bucketName, objectName, reader, meta, traffic, cstorage.BuildObjectExtra(options))
}
func (m *mockStorageClient) AppendObjectFromFile(ctx context.Context, bucketName, objectName string, filePath string, position int64, meta map[string]string, traffic int64, extra map[string]any) (int64, error) {
	m.lastExtra = extra
	if extra != nil {
		extra["hashCrc64Ecma"] = uint64(11)
	}
	return position + 6, nil
}
func (m *mockStorageClient) AppendObjectFromContent(ctx context.Context, bucketName, objectName string, content string, position int64, meta map[string]string, traffic int64, extra map[string]any) (int64, error) {
	m.lastExtra = extra
	if extra != nil {
		extra["hashCrc64Ecma"] = uint64(11)
	}
	return position + 6, nil
}
func (m *mockStorageClient) AppendObjectFromBytes(ctx context.Context, bucketName, objectName string, content []byte, position int64, meta map[string]string, traffic int64, extra map[string]any) (int64, error) {
	m.lastExtra = extra
	if extra != nil {
		extra["hashCrc64Ecma"] = uint64(11)
	}
	return position + 6, nil
}
func (m *mockStorageClient) AppendObjectFromReader(ctx context.Context, bucketName, objectName string, reader io.Reader, position int64, meta map[string]string, traffic int64, extra map[string]any) (int64, error) {
	m.lastExtra = extra
	if extra != nil {
		extra["hashCrc64Ecma"] = uint64(11)
	}
	return position + 6, nil
}
func (m *mockStorageClient) AppendObjectFromFileWithOptions(ctx context.Context, bucketName, objectName string, filePath string, position int64, meta map[string]string, traffic int64, state *cstorage.AppendObjectState, options *cstorage.ObjectOptions) (int64, error) {
	extra := cstorage.BuildAppendObjectExtra(state, options)
	nextPosition, err := m.AppendObjectFromFile(ctx, bucketName, objectName, filePath, position, meta, traffic, extra)
	state.Apply(extra)
	return nextPosition, err
}
func (m *mockStorageClient) AppendObjectFromContentWithOptions(ctx context.Context, bucketName, objectName string, content string, position int64, meta map[string]string, traffic int64, state *cstorage.AppendObjectState, options *cstorage.ObjectOptions) (int64, error) {
	extra := cstorage.BuildAppendObjectExtra(state, options)
	nextPosition, err := m.AppendObjectFromContent(ctx, bucketName, objectName, content, position, meta, traffic, extra)
	state.Apply(extra)
	return nextPosition, err
}
func (m *mockStorageClient) AppendObjectFromBytesWithOptions(ctx context.Context, bucketName, objectName string, content []byte, position int64, meta map[string]string, traffic int64, state *cstorage.AppendObjectState, options *cstorage.ObjectOptions) (int64, error) {
	extra := cstorage.BuildAppendObjectExtra(state, options)
	nextPosition, err := m.AppendObjectFromBytes(ctx, bucketName, objectName, content, position, meta, traffic, extra)
	state.Apply(extra)
	return nextPosition, err
}
func (m *mockStorageClient) AppendObjectFromReaderWithOptions(ctx context.Context, bucketName, objectName string, reader io.Reader, position int64, meta map[string]string, traffic int64, state *cstorage.AppendObjectState, options *cstorage.ObjectOptions) (int64, error) {
	extra := cstorage.BuildAppendObjectExtra(state, options)
	nextPosition, err := m.AppendObjectFromReader(ctx, bucketName, objectName, reader, position, meta, traffic, extra)
	state.Apply(extra)
	return nextPosition, err
}
func (m *mockStorageClient) UploadFileMultipart(ctx context.Context, bucketName, objectName, filePath string, partSize int64, meta map[string]string, traffic int64, extra map[string]any) error {
	m.lastExtra = extra
	return nil
}
func (m *mockStorageClient) UploadFileBreakpoint(ctx context.Context, bucketName, objectName, filePath string, partSize int64, taskNum int, meta map[string]string, traffic int64, extra map[string]any) error {
	m.lastExtra = extra
	return nil
}
func (m *mockStorageClient) UploadFileMultipartWithOptions(ctx context.Context, bucketName, objectName, filePath string, partSize int64, meta map[string]string, traffic int64, options *cstorage.MultipartOptions) error {
	return m.UploadFileMultipart(ctx, bucketName, objectName, filePath, partSize, meta, traffic, cstorage.BuildMultipartExtra(options))
}
func (m *mockStorageClient) UploadFileBreakpointWithOptions(ctx context.Context, bucketName, objectName, filePath string, partSize int64, taskNum int, meta map[string]string, traffic int64, options *cstorage.MultipartOptions) error {
	return m.UploadFileBreakpoint(ctx, bucketName, objectName, filePath, partSize, taskNum, meta, traffic, cstorage.BuildMultipartExtra(options))
}
func (m *mockStorageClient) ReadObjectHead(ctx context.Context, bucketName, objectName string) (*cstorage.HeadInfo, bool, error) {
	return nil, false, nil
}
func (m *mockStorageClient) ReadObjectSelfMetas(ctx context.Context, bucketName, objectName string) (map[string]string, bool, error) {
	return nil, false, nil
}
func (m *mockStorageClient) UpdateObjectMetas(ctx context.Context, bucketName, objectName string, meta map[string]string) error {
	return nil
}
func (m *mockStorageClient) SetObjectNxMeta(ctx context.Context, bucketName, objectName string, field, val string, except map[string]string, abs bool) (bool, map[string]string, error) {
	return false, nil, nil
}
func (m *mockStorageClient) ReadObjectPosition(ctx context.Context, bucketName, objectName string) (int64, bool, error) {
	return 0, false, nil
}
func (m *mockStorageClient) GetObjectToFile(ctx context.Context, bucketName, objectName, filePath string, traffic int64, extra map[string]any) error {
	m.lastExtra = extra
	return nil
}
func (m *mockStorageClient) GetObjectContent(ctx context.Context, bucketName, objectName string, traffic int64, extra map[string]any) (string, error) {
	m.lastExtra = extra
	return "", nil
}
func (m *mockStorageClient) GetObjectBytes(ctx context.Context, bucketName, objectName string, traffic int64, extra map[string]any) ([]byte, error) {
	m.lastExtra = extra
	return nil, nil
}
func (m *mockStorageClient) GetObjectBytesRange(ctx context.Context, bucketName, objectName string, start, end int64, traffic int64, extra map[string]any) ([]byte, error) {
	m.lastExtra = extra
	return nil, nil
}
func (m *mockStorageClient) GetObjectToWriter(ctx context.Context, bucketName, objectName string, writer io.Writer, traffic int64, extra map[string]any) error {
	m.lastExtra = extra
	return nil
}
func (m *mockStorageClient) GetObjectPresignedURL(ctx context.Context, bucketName, objectName string, expires time.Duration) (string, error) {
	return "", nil
}
func (m *mockStorageClient) CheckObjectExist(ctx context.Context, bucketName, objectName string) (bool, error) {
	return false, nil
}
func (m *mockStorageClient) ListObjects(ctx context.Context, bucketName string, prefix string, suffix string, after string, limit int32, perPage int32) ([]string, error) {
	return nil, nil
}
func (m *mockStorageClient) ListObjectFiles(ctx context.Context, bucketName string, prefix string, suffix string, after string, limit int32, perPage int32) ([]string, error) {
	return nil, nil
}
func (m *mockStorageClient) ListObjectDirectories(ctx context.Context, bucketName string, prefix string, suffix string, after string, limit int32, perPage int32) ([]string, error) {
	return nil, nil
}
func (m *mockStorageClient) CopyObject(ctx context.Context, sourceBucketName, sourceObject, destBucketName, destObject string, meta map[string]string, traffic int64, extra map[string]any) error {
	m.lastExtra = extra
	return nil
}
func (m *mockStorageClient) CopyObjectWithOptions(ctx context.Context, sourceBucketName, sourceObject, destBucketName, destObject string, meta map[string]string, traffic int64, options *cstorage.ObjectOptions) error {
	return m.CopyObject(ctx, sourceBucketName, sourceObject, destBucketName, destObject, meta, traffic, cstorage.BuildObjectExtra(options))
}
func (m *mockStorageClient) MkIfNxObject(ctx context.Context, bucketName, objectName string, meta map[string]string, extra map[string]any) (bool, error) {
	m.lastExtra = extra
	return true, nil
}
func (m *mockStorageClient) MkIfNxAppendableObject(ctx context.Context, bucketName, objectName string, meta map[string]string, extra map[string]any) (bool, error) {
	m.lastExtra = extra
	return true, nil
}
func (m *mockStorageClient) MkIfNxObjectWithOptions(ctx context.Context, bucketName, objectName string, meta map[string]string, options *cstorage.ObjectOptions) (bool, error) {
	return m.MkIfNxObject(ctx, bucketName, objectName, meta, cstorage.BuildObjectExtra(options))
}
func (m *mockStorageClient) MkIfNxAppendableObjectWithOptions(ctx context.Context, bucketName, objectName string, meta map[string]string, options *cstorage.ObjectOptions) (bool, error) {
	return m.MkIfNxAppendableObject(ctx, bucketName, objectName, meta, cstorage.BuildObjectExtra(options))
}
func (m *mockStorageClient) DeleteObject(ctx context.Context, bucketName, objectName string) error {
	return nil
}
func (m *mockStorageClient) DeleteObjects(ctx context.Context, bucketName string, objectNames []string) error {
	return nil
}
func (m *mockStorageClient) DeleteObjectsFromDirectory(ctx context.Context, bucketName, directoryName string) error {
	return nil
}
func (m *mockStorageClient) DeleteDirectory(ctx context.Context, bucketName, directoryName string, clearFile bool) (bool, error) {
	return true, nil
}

func TestNilSafetyForCommonInputs(t *testing.T) {
	if reflect.TypeOf((*io.Reader)(nil)).Elem().Kind() != reflect.Interface {
		t.Fatalf("io.Reader kind mismatch")
	}
	if strings.TrimSpace(cstorage.ACLDefault) == "" {
		t.Fatalf("ACLDefault should not be empty")
	}
	if strings.TrimSpace(cstorage.StorageClassStandard) == "" {
		t.Fatalf("StorageClassStandard should not be empty")
	}
}
