package aliyun

import (
	"context"
	"io"

	"github.com/admobile-open/go-cloud-adapter/cloud/storage"
)

func (c *Client) PutObjectFromFileWithOptions(ctx context.Context, bucketName, objectName, filePath string, meta map[string]string, traffic int64, options *storage.ObjectOptions) error {
	return c.PutObjectFromFile(ctx, bucketName, objectName, filePath, meta, traffic, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) PutObjectFromContentWithOptions(ctx context.Context, bucketName, objectName, content string, meta map[string]string, traffic int64, options *storage.ObjectOptions) error {
	return c.PutObjectFromContent(ctx, bucketName, objectName, content, meta, traffic, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) PutObjectFromBytesWithOptions(ctx context.Context, bucketName, objectName string, content []byte, meta map[string]string, traffic int64, options *storage.ObjectOptions) error {
	return c.PutObjectFromBytes(ctx, bucketName, objectName, content, meta, traffic, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) PutObjectFromReaderWithOptions(ctx context.Context, bucketName, objectName string, reader io.Reader, meta map[string]string, traffic int64, options *storage.ObjectOptions) error {
	return c.PutObjectFromReader(ctx, bucketName, objectName, reader, meta, traffic, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) AppendObjectFromFileWithOptions(ctx context.Context, bucketName, objectName string, filePath string, position int64, meta map[string]string, traffic int64, state *storage.AppendObjectState, options *storage.ObjectOptions) (int64, error) {
	extra := storage.BuildAppendObjectExtra(state, options)
	nextPosition, err := c.AppendObjectFromFile(ctx, bucketName, objectName, filePath, position, meta, traffic, extraOrNil(extra))
	state.Apply(extra)
	return nextPosition, err
}

func (c *Client) AppendObjectFromContentWithOptions(ctx context.Context, bucketName, objectName string, content string, position int64, meta map[string]string, traffic int64, state *storage.AppendObjectState, options *storage.ObjectOptions) (int64, error) {
	extra := storage.BuildAppendObjectExtra(state, options)
	nextPosition, err := c.AppendObjectFromContent(ctx, bucketName, objectName, content, position, meta, traffic, extraOrNil(extra))
	state.Apply(extra)
	return nextPosition, err
}

func (c *Client) AppendObjectFromBytesWithOptions(ctx context.Context, bucketName, objectName string, content []byte, position int64, meta map[string]string, traffic int64, state *storage.AppendObjectState, options *storage.ObjectOptions) (int64, error) {
	extra := storage.BuildAppendObjectExtra(state, options)
	nextPosition, err := c.AppendObjectFromBytes(ctx, bucketName, objectName, content, position, meta, traffic, extraOrNil(extra))
	state.Apply(extra)
	return nextPosition, err
}

func (c *Client) AppendObjectFromReaderWithOptions(ctx context.Context, bucketName, objectName string, reader io.Reader, position int64, meta map[string]string, traffic int64, state *storage.AppendObjectState, options *storage.ObjectOptions) (int64, error) {
	extra := storage.BuildAppendObjectExtra(state, options)
	nextPosition, err := c.AppendObjectFromReader(ctx, bucketName, objectName, reader, position, meta, traffic, extraOrNil(extra))
	state.Apply(extra)
	return nextPosition, err
}

func (c *Client) UploadFileMultipartWithOptions(ctx context.Context, bucketName, objectName, filePath string, partSize int64, meta map[string]string, traffic int64, options *storage.MultipartOptions) error {
	return c.UploadFileMultipart(ctx, bucketName, objectName, filePath, partSize, meta, traffic, extraOrNil(storage.BuildMultipartExtra(options)))
}

func (c *Client) UploadFileBreakpointWithOptions(ctx context.Context, bucketName, objectName, filePath string, partSize int64, taskNum int, meta map[string]string, traffic int64, options *storage.MultipartOptions) error {
	return c.UploadFileBreakpoint(ctx, bucketName, objectName, filePath, partSize, taskNum, meta, traffic, extraOrNil(storage.BuildMultipartExtra(options)))
}

func (c *Client) CopyObjectWithOptions(ctx context.Context, sourceBucketName, sourceObject, destBucketName, destObject string, meta map[string]string, traffic int64, options *storage.ObjectOptions) error {
	return c.CopyObject(ctx, sourceBucketName, sourceObject, destBucketName, destObject, meta, traffic, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) MkIfNxObjectWithOptions(ctx context.Context, bucketName, objectName string, meta map[string]string, options *storage.ObjectOptions) (bool, error) {
	return c.MkIfNxObject(ctx, bucketName, objectName, meta, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) MkIfNxAppendableObjectWithOptions(ctx context.Context, bucketName, objectName string, meta map[string]string, options *storage.ObjectOptions) (bool, error) {
	return c.MkIfNxAppendableObject(ctx, bucketName, objectName, meta, extraOrNil(storage.BuildObjectExtra(options)))
}

func extraOrNil(extra map[string]any) map[string]any {
	if len(extra) == 0 {
		return nil
	}
	return extra
}
