package volc

import (
	"fmt"
	"strings"

	"github.com/admobile-open/go-cloud-adapter/cloud"
	clog "github.com/admobile-open/go-cloud-adapter/cloud/log"
	"github.com/admobile-open/go-cloud-adapter/pkg/util"

	"errors"

	"github.com/volcengine/volc-sdk-golang/service/tls"
)

// Client 封装火山云 TLS 的日志查询能力。
type Client struct {
	clog.BaseClient            // 提供 SQL 模板注册、格式化和分页语句拼接能力。
	instance        tls.Client // 执行火山云 TLS 查询的 SDK 客户端。
	projectId       string     // 火山云项目 ID。
	topicId         string     // 火山云日志主题 ID。
}

func NewClient(conf *Config, projectId string, topicId string) *Client {
	return &Client{
		BaseClient: clog.BaseClient{
			Sqls: make(map[string]clog.Sql),
		},
		instance:  tls.NewClient(conf.Endpoint, conf.AccessKeyId, conf.AccessKeySecret, conf.SecurityToken, conf.Region),
		projectId: projectId,
		topicId:   topicId,
	}
}

func (c *Client) Provider() string {
	return cloud.VolcProvider()
}

func (c *Client) Project() string {
	return c.projectId
}

func (c *Client) Store() string {
	return c.topicId
}

func (c *Client) GetLogs(sqlName string, formats []any, st int64, et int64, limit int64, reverse bool, extra map[string]any) (*clog.LogsResult, error) {
	if limit <= 0 {
		return &clog.LogsResult{
			Complete: true,
			More:     false,
			Logs:     make([]map[string]string, 0),
		}, nil
	}

	sql, ok := c.FormatSql(sqlName, formats)
	if !ok {
		return nil, errors.New("sql not found")
	}

	request := &tls.SearchLogsRequest{
		TopicID:   c.topicId,
		Query:     sql,
		StartTime: st,
		EndTime:   et,
		Limit:     int(limit),
	}

	if extra != nil {
		if _context, ok := extra["context"].(string); ok {
			request.Context = _context
		}
	}

	if reverse {
		request.Sort = "desc"
	} else {
		request.Sort = "asc"
	}

	resp, err := c.instance.SearchLogs(request)
	if err != nil {
		return nil, err
	}

	result := &clog.LogsResult{
		Complete: strings.EqualFold(resp.Status, "complete"),
		Count:    int64(len(resp.Logs)),
		Logs:     make([]map[string]string, 0, len(resp.Logs)),
	}
	result.More = result.Count >= limit

	// WARINIG: 火山云的连续查询依赖 context 所以这里会对传入的 extra进行写操作
	// 使用该方法时候需要确保 extra 的写安全
	if extra != nil {
		extra["context"] = resp.Context
	}

	for _, it := range resp.Logs {
		tmp := map[string]string{}

		for k, v := range it {
			vStr, _err := util.AnyToString(v)
			if _err != nil {
				_err = fmt.Errorf("log value convert failed: k:%s, val:%v, err:%v \n", k, v, _err.Error())
				return nil, _err
			}
			tmp[k] = vStr
		}
		result.Logs = append(result.Logs, tmp)
	}

	switch strings.ToLower(resp.Status) {
	case "incomplete":
		err = errors.New("logs not complete")
	case "error":
		err = errors.New("logs search err")
	case "time_out":
		err = errors.New("logs search timeout")
	}

	return result, err
}

func (c *Client) GetLogsWithOptions(sqlName string, formats []any, st int64, et int64, limit int64, reverse bool, state *clog.LogQueryState, options *clog.LogQueryOptions) (*clog.LogsResult, error) {
	extra := clog.BuildLogQueryExtra(state, options)
	result, err := c.GetLogs(sqlName, formats, st, et, limit, reverse, extraOrNil(extra))
	state.Apply(extra)
	return result, err
}

func (c *Client) SelectLogs(sqlName string, formats []any, st int64, et int64, offset int64, limit int64, extra map[string]any) (*clog.LogsResult, error) {
	if limit <= 0 {
		return &clog.LogsResult{
			Complete: true,
			More:     false,
			Logs:     make([]map[string]string, 0),
		}, nil
	}

	sql, ok := c.FormatSql(sqlName, formats)
	if !ok {
		return nil, errors.New("sql not found")
	}

	sql = c.WithOffsetLimit(sql, offset, limit)

	request := &tls.SearchLogsRequest{
		TopicID:   c.topicId,
		Query:     sql,
		StartTime: st,
		EndTime:   et,
	}

	resp, err := c.instance.SearchLogs(request)
	if err != nil {
		return nil, err
	}

	if resp.AnalysisResult == nil {
		resp.AnalysisResult = &tls.AnalysisResult{
			Schema: []string{},
			Type:   make(map[string]string, 0),
			Data:   make([]map[string]interface{}, 0),
		}
	}

	result := &clog.LogsResult{
		Complete: strings.EqualFold(resp.Status, "complete"),
		Count:    int64(len(resp.AnalysisResult.Data)),
		Logs:     make([]map[string]string, 0, len(resp.AnalysisResult.Data)),
	}
	result.More = result.Count >= limit

	for _, logs := range resp.AnalysisResult.Data {
		tmp := map[string]string{}
		for k, v := range logs {
			vStr, _err := util.AnyToString(v)
			if _err != nil {
				_err = fmt.Errorf("log value convert failed: k:%s, err:%v", k, _err.Error())
				return nil, _err
			}
			tmp[k] = vStr
		}
		result.Logs = append(result.Logs, tmp)
	}

	switch strings.ToLower(resp.Status) {
	case "incomplete":
		err = errors.New("logs not complete")
	case "error":
		err = errors.New("logs search err")
	case "time_out":
		err = errors.New("logs search timeout")
	}

	return result, err
}

func (c *Client) SelectLogsWithOptions(sqlName string, formats []any, st int64, et int64, offset int64, limit int64, options *clog.LogQueryOptions) (*clog.LogsResult, error) {
	return c.SelectLogs(sqlName, formats, st, et, offset, limit, extraOrNil(clog.BuildLogQueryExtra(nil, options)))
}

func extraOrNil(extra map[string]any) map[string]any {
	if len(extra) == 0 {
		return nil
	}
	return extra
}
