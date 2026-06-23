package aliyun

import (
	"io"

	"github.com/admobile-open/go-cloud-adapter/cloud/storage"
)

func (c *Client) PutObjectFromFileWithOptions(bucketName, objectName, filePath string, meta map[string]string, traffic int64, options *storage.ObjectOptions) error {
	return c.PutObjectFromFile(bucketName, objectName, filePath, meta, traffic, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) PutObjectFromContentWithOptions(bucketName, objectName, content string, meta map[string]string, traffic int64, options *storage.ObjectOptions) error {
	return c.PutObjectFromContent(bucketName, objectName, content, meta, traffic, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) PutObjectFromBytesWithOptions(bucketName, objectName string, content []byte, meta map[string]string, traffic int64, options *storage.ObjectOptions) error {
	return c.PutObjectFromBytes(bucketName, objectName, content, meta, traffic, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) PutObjectFromReaderWithOptions(bucketName, objectName string, reader io.Reader, meta map[string]string, traffic int64, options *storage.ObjectOptions) error {
	return c.PutObjectFromReader(bucketName, objectName, reader, meta, traffic, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) AppendObjectFromFileWithOptions(bucketName, objectName string, filePath string, position int64, meta map[string]string, traffic int64, state *storage.AppendObjectState, options *storage.ObjectOptions) (int64, error) {
	extra := storage.BuildAppendObjectExtra(state, options)
	nextPosition, err := c.AppendObjectFromFile(bucketName, objectName, filePath, position, meta, traffic, extraOrNil(extra))
	state.Apply(extra)
	return nextPosition, err
}

func (c *Client) AppendObjectFromContentWithOptions(bucketName, objectName string, content string, position int64, meta map[string]string, traffic int64, state *storage.AppendObjectState, options *storage.ObjectOptions) (int64, error) {
	extra := storage.BuildAppendObjectExtra(state, options)
	nextPosition, err := c.AppendObjectFromContent(bucketName, objectName, content, position, meta, traffic, extraOrNil(extra))
	state.Apply(extra)
	return nextPosition, err
}

func (c *Client) AppendObjectFromBytesWithOptions(bucketName, objectName string, content []byte, position int64, meta map[string]string, traffic int64, state *storage.AppendObjectState, options *storage.ObjectOptions) (int64, error) {
	extra := storage.BuildAppendObjectExtra(state, options)
	nextPosition, err := c.AppendObjectFromBytes(bucketName, objectName, content, position, meta, traffic, extraOrNil(extra))
	state.Apply(extra)
	return nextPosition, err
}

func (c *Client) AppendObjectFromReaderWithOptions(bucketName, objectName string, reader io.Reader, position int64, meta map[string]string, traffic int64, state *storage.AppendObjectState, options *storage.ObjectOptions) (int64, error) {
	extra := storage.BuildAppendObjectExtra(state, options)
	nextPosition, err := c.AppendObjectFromReader(bucketName, objectName, reader, position, meta, traffic, extraOrNil(extra))
	state.Apply(extra)
	return nextPosition, err
}

func (c *Client) UploadFileMultipartWithOptions(bucketName, objectName, filePath string, partSize int64, meta map[string]string, traffic int64, options *storage.MultipartOptions) error {
	return c.UploadFileMultipart(bucketName, objectName, filePath, partSize, meta, traffic, extraOrNil(storage.BuildMultipartExtra(options)))
}

func (c *Client) UploadFileBreakpointWithOptions(bucketName, objectName, filePath string, partSize int64, taskNum int, meta map[string]string, traffic int64, options *storage.MultipartOptions) error {
	return c.UploadFileBreakpoint(bucketName, objectName, filePath, partSize, taskNum, meta, traffic, extraOrNil(storage.BuildMultipartExtra(options)))
}

func (c *Client) CopyObjectWithOptions(sourceBucketName, sourceObject, destBucketName, destObject string, meta map[string]string, traffic int64, options *storage.ObjectOptions) error {
	return c.CopyObject(sourceBucketName, sourceObject, destBucketName, destObject, meta, traffic, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) MkIfNxObjectWithOptions(bucketName, objectName string, meta map[string]string, options *storage.ObjectOptions) (bool, error) {
	return c.MkIfNxObject(bucketName, objectName, meta, extraOrNil(storage.BuildObjectExtra(options)))
}

func (c *Client) MkIfNxAppendableObjectWithOptions(bucketName, objectName string, meta map[string]string, options *storage.ObjectOptions) (bool, error) {
	return c.MkIfNxAppendableObject(bucketName, objectName, meta, extraOrNil(storage.BuildObjectExtra(options)))
}

func extraOrNil(extra map[string]any) map[string]any {
	if len(extra) == 0 {
		return nil
	}
	return extra
}
