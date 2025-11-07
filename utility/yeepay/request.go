package yeepay

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"yinglianai.com/utility/yeepay/consts"
)

func (c *Client) getBaseUrl(path string) string {
	if c.testUrl != "" {
		return c.testUrl + path
	}
	if 0 != len(path) || strings.HasPrefix(path, "/yos") {
		return consts.YosServerRoot + path
	}
	return consts.ServerRoot + path
}

func (c *Client) doGet(ctx context.Context, path string, bm map[string]any) (res *http.Response, bs []byte, err error) {
	resp, err := c.Client.Clone().
		//SetContentType("multipart/form-data").
		Get(ctx, c.getBaseUrl(path), bm)
	if err != nil {
		return nil, nil, err
	}
	defer func() { resp.Close() }()
	bs = resp.ReadAll()

	if err = checkResponse(resp.Response); err != nil {
		return nil, nil, err
	}
	return resp.Response, bs, nil
}

func (c *Client) doPost(ctx context.Context, path string, bm map[string]any) (res *http.Response, bs []byte, err error) {
	resp, err := c.Client.Clone().
		Post(ctx, c.getBaseUrl(path), bm)
	if err != nil {
		return nil, nil, err
	}
	defer func() { resp.Close() }()
	bs = resp.ReadAll()

	if err = checkResponse(resp.Response); err != nil {
		return nil, nil, err
	}
	return resp.Response, bs, nil
}

func (c *Client) doPostJson(ctx context.Context, path string, bm map[string]any) (res *http.Response, bs []byte, err error) {
	resp, err := c.Client.Clone().ContentType(`application/json`).Post(ctx, c.getBaseUrl(path), bm)
	if err != nil {
		return nil, nil, err
	}
	defer func() { resp.Close() }()
	bs = resp.ReadAll()

	if err = checkResponse(resp.Response); err != nil {
		return nil, nil, err
	}
	return resp.Response, bs, nil
}

func (c *Client) doPostFile(ctx context.Context, path, fieldName, fileName string, fileContent io.Reader) (res *http.Response, bs []byte, err error) {
	tr := otel.GetTracerProvider().Tracer("httpClient")
	ctx, span := tr.Start(ctx, path, trace.WithSpanKind(trace.SpanKindClient))
	defer span.End()

	span.SetAttributes(gtrace.CommonLabels()...)

	req, err := c.createRequestFormFile(ctx, c.getBaseUrl(path), fieldName, filepath.Base(fileName), fileContent)
	if err != nil {
		return nil, nil, err
	}
	err = c.signatureRequest(req)
	if err != nil {
		return nil, nil, err
	}
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))
	resp, err := c.Client.Clone().Client.Do(req)
	if err != nil {
		span.SetStatus(codes.Error, fmt.Sprintf(`%+v`, err))
		return nil, nil, err
	}
	defer func() { resp.Body.Close() }()
	bs, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	if err = checkResponse(resp); err != nil {
		return nil, nil, err
	}
	return resp, bs, nil
}

func (c *Client) createRequestFormFile(ctx context.Context, path, fieldName, fileName string, fileContent io.Reader,
) (*http.Request, error) {
	buffer := bytes.NewBuffer(nil)
	writer := multipart.NewWriter(buffer)

	part, err := writer.CreateFormFile(fieldName, fileName)
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(part, fileContent)
	if err != nil {
		return nil, err
	}
	_ = writer.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, path, buffer)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req, nil
}

// checkResponse 校验请求是否成功
func checkResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
		return nil
	}
	return &ApiError{
		StatusCode: resp.StatusCode,
		Response:   resp,
	}
}

func (c *Client) getRequestID(ctx context.Context) string {
	if traceID := gctx.CtxId(ctx); traceID != "" {
		return traceID
	}
	return uuid.New().String()
}
