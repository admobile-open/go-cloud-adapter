package storage

import (
	"context"
	"io"
	"time"
)

// Client 定义对象存储适配器的统一能力，屏蔽不同云厂商 SDK 的调用差异。
type Client interface {
	Provider() string

	PutObjectFromFile(ctx context.Context, bucketName, objectName, filePath string, meta map[string]string, traffic int64, extra map[string]any) error
	PutObjectFromContent(ctx context.Context, bucketName, objectName, content string, meta map[string]string, traffic int64, extra map[string]any) error
	PutObjectFromBytes(ctx context.Context, bucketName, objectName string, content []byte, meta map[string]string, traffic int64, extra map[string]any) error
	PutObjectFromReader(ctx context.Context, bucketName, objectName string, reader io.Reader, meta map[string]string, traffic int64, extra map[string]any) error
	PutObjectFromFileWithOptions(ctx context.Context, bucketName, objectName, filePath string, meta map[string]string, traffic int64, options *ObjectOptions) error
	PutObjectFromContentWithOptions(ctx context.Context, bucketName, objectName, content string, meta map[string]string, traffic int64, options *ObjectOptions) error
	PutObjectFromBytesWithOptions(ctx context.Context, bucketName, objectName string, content []byte, meta map[string]string, traffic int64, options *ObjectOptions) error
	PutObjectFromReaderWithOptions(ctx context.Context, bucketName, objectName string, reader io.Reader, meta map[string]string, traffic int64, options *ObjectOptions) error

	AppendObjectFromFile(ctx context.Context, bucketName, objectName string, filePath string, position int64, meta map[string]string, traffic int64, extra map[string]any) (int64, error)
	AppendObjectFromContent(ctx context.Context, bucketName, objectName string, content string, position int64, meta map[string]string, traffic int64, extra map[string]any) (int64, error)
	AppendObjectFromBytes(ctx context.Context, bucketName, objectName string, content []byte, position int64, meta map[string]string, traffic int64, extra map[string]any) (int64, error)
	AppendObjectFromReader(ctx context.Context, bucketName, objectName string, reader io.Reader, position int64, meta map[string]string, traffic int64, extra map[string]any) (int64, error)
	AppendObjectFromFileWithOptions(ctx context.Context, bucketName, objectName string, filePath string, position int64, meta map[string]string, traffic int64, state *AppendObjectState, options *ObjectOptions) (int64, error)
	AppendObjectFromContentWithOptions(ctx context.Context, bucketName, objectName string, content string, position int64, meta map[string]string, traffic int64, state *AppendObjectState, options *ObjectOptions) (int64, error)
	AppendObjectFromBytesWithOptions(ctx context.Context, bucketName, objectName string, content []byte, position int64, meta map[string]string, traffic int64, state *AppendObjectState, options *ObjectOptions) (int64, error)
	AppendObjectFromReaderWithOptions(ctx context.Context, bucketName, objectName string, reader io.Reader, position int64, meta map[string]string, traffic int64, state *AppendObjectState, options *ObjectOptions) (int64, error)

	UploadFileMultipart(ctx context.Context, bucketName, objectName, filePath string, partSize int64, meta map[string]string, traffic int64, extra map[string]any) error
	UploadFileBreakpoint(ctx context.Context, bucketName, objectName, filePath string, partSize int64, taskNum int, meta map[string]string, traffic int64, extra map[string]any) error
	UploadFileMultipartWithOptions(ctx context.Context, bucketName, objectName, filePath string, partSize int64, meta map[string]string, traffic int64, options *MultipartOptions) error
	UploadFileBreakpointWithOptions(ctx context.Context, bucketName, objectName, filePath string, partSize int64, taskNum int, meta map[string]string, traffic int64, options *MultipartOptions) error

	ReadObjectHead(ctx context.Context, bucketName, objectName string) (*HeadInfo, bool, error)
	ReadObjectSelfMetas(ctx context.Context, bucketName, objectName string) (map[string]string, bool, error)
	UpdateObjectMetas(ctx context.Context, bucketName, objectName string, meta map[string]string) error
	SetObjectNxMeta(ctx context.Context, bucketName, objectName string, field, val string, except map[string]string, abs bool) (bool, map[string]string, error)
	ReadObjectPosition(ctx context.Context, bucketName, objectName string) (int64, bool, error)

	GetObjectToFile(ctx context.Context, bucketName, objectName, filePath string, traffic int64, extra map[string]any) error
	GetObjectContent(ctx context.Context, bucketName, objectName string, traffic int64, extra map[string]any) (string, error)
	GetObjectBytes(ctx context.Context, bucketName, objectName string, traffic int64, extra map[string]any) ([]byte, error)
	GetObjectBytesRange(ctx context.Context, bucketName, objectName string, start, end int64, traffic int64, extra map[string]any) ([]byte, error)
	GetObjectToWriter(ctx context.Context, bucketName, objectName string, writer io.Writer, traffic int64, extra map[string]any) error
	// GetObjectPresignedURL 为私有对象生成一个可通过 HTTP GET 下载的预签名链接。
	// expires 是从当前时间开始的链接有效时长；具体上限由云厂商及其签名配置决定。
	GetObjectPresignedURL(ctx context.Context, bucketName, objectName string, expires time.Duration) (string, error)

	CheckObjectExist(ctx context.Context, bucketName, objectName string) (bool, error)
	ListObjects(ctx context.Context, bucketName string, prefix string, suffix string, after string, limit int32, perPage int32) ([]string, error)
	ListObjectFiles(ctx context.Context, bucketName string, prefix string, suffix string, after string, limit int32, perPage int32) ([]string, error)
	ListObjectDirectories(ctx context.Context, bucketName string, prefix string, suffix string, after string, limit int32, perPage int32) ([]string, error)

	CopyObject(ctx context.Context, sourceBucketName, sourceObject, destBucketName, destObject string, meta map[string]string, traffic int64, extra map[string]any) error
	CopyObjectWithOptions(ctx context.Context, sourceBucketName, sourceObject, destBucketName, destObject string, meta map[string]string, traffic int64, options *ObjectOptions) error

	MkIfNxObject(ctx context.Context, bucketName, objectName string, meta map[string]string, extra map[string]any) (bool, error)
	MkIfNxAppendableObject(ctx context.Context, bucketName, objectName string, meta map[string]string, extra map[string]any) (bool, error)
	MkIfNxObjectWithOptions(ctx context.Context, bucketName, objectName string, meta map[string]string, options *ObjectOptions) (bool, error)
	MkIfNxAppendableObjectWithOptions(ctx context.Context, bucketName, objectName string, meta map[string]string, options *ObjectOptions) (bool, error)

	DeleteObject(ctx context.Context, bucketName, objectName string) error
	DeleteObjects(ctx context.Context, bucketName string, objectNames []string) error
	DeleteObjectsFromDirectory(ctx context.Context, bucketName, directoryName string) error
	DeleteDirectory(ctx context.Context, bucketName, directoryName string, clearFile bool) (bool, error)
}
