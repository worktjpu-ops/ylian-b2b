package otel

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/contrib/metric/otelmetric/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gipv4"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/genv"
	"github.com/gogf/gf/v2/util/gmode"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.20.0"
)

// SetupOTel 初始化 OpenTelemetry
func SetupOTel(serviceName string) (func(), error) {
	endpoint := genv.Get("OTEL_ENDPOINT", "")
	if endpoint.String() == "" {
		return func() {}, nil
	}

	traceToken := genv.Get("OTEL_OTKEN", "")
	traceFunc, err := setupTrace(serviceName, endpoint.String(), traceToken.String())
	if err != nil {
		return nil, err
	}
	metricFunc, err := setupMetric(serviceName, endpoint.String(), traceToken.String())
	if err != nil {
		return nil, err
	}
	return func() {
		traceFunc()
		metricFunc()
	}, nil
}

const (
	tracerHostnameTagKey = "hostname"
)

// setupTrace 自定义跟踪，来源 github.com/gogf/gf/contrib/trace/otlpgrpc/otlpgrpc.Init
func setupTrace(serviceName, endpoint, traceToken string) (func(), error) {
	// Try retrieving host ip for tracing info.
	var (
		intranetIPArray, err = gipv4.GetIntranetIpArray()
		hostIP               = "NoHostIpFound"
		authorization        = "authorization" // otel token header
	)

	if err != nil {
		return nil, err
	}

	if len(intranetIPArray) == 0 {
		if intranetIPArray, err = gipv4.GetIpArray(); err != nil {
			return nil, err
		}
	}
	if len(intranetIPArray) > 0 {
		hostIP = intranetIPArray[0]
	}
	if strings.Contains(endpoint, "aliyuncs") {
		authorization = "Authentication" // aliyun token header
	}

	ctx := context.Background()
	traceExp, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithInsecure(),
		otlptracegrpc.WithEndpoint(endpoint),
		otlptracegrpc.WithHeaders(map[string]string{authorization: traceToken}),
	)
	if err != nil {
		return nil, err
	}
	res, err := resource.New(ctx,
		resource.WithFromEnv(),
		resource.WithProcess(),
		resource.WithTelemetrySDK(),
		resource.WithHost(),
		resource.WithAttributes(
			// The name of the service displayed on the traceback end。
			semconv.ServiceNameKey.String(serviceName),
			semconv.DeploymentEnvironmentKey.String(gmode.Mode()),
			semconv.HostNameKey.String(hostIP),
			attribute.String(tracerHostnameTagKey, hostIP),
		),
	)
	if err != nil {
		return nil, err
	}

	bsp := sdktrace.NewBatchSpanProcessor(traceExp)
	tracerProvider := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithResource(res),
		sdktrace.WithSpanProcessor(bsp),
	)

	// Set the global propagator to traceContext (not set by default).
	otel.SetTextMapPropagator(propagation.TraceContext{})
	otel.SetTracerProvider(tracerProvider)

	return func() {
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		if err = tracerProvider.Shutdown(ctx); err != nil {
			g.Log().Errorf(ctx, "Shutdown tracerProvider failed err:%+v", err)
		} else {
			g.Log().Debug(ctx, "Shutdown tracerProvider success")
		}
	}, nil
}

func setupMetric(serviceName, endpoint string, traceToken string) (func(), error) {
	var (
		intranetIPArray, err = gipv4.GetIntranetIpArray()
		hostIP               = "NoHostIpFound"
		authorization        = "authorization" // otel token header
	)

	if err != nil {
		return nil, err
	}

	if len(intranetIPArray) == 0 {
		if intranetIPArray, err = gipv4.GetIpArray(); err != nil {
			return nil, err
		}
	}
	if len(intranetIPArray) > 0 {
		hostIP = intranetIPArray[0]
	}

	var ctx = gctx.New()
	if strings.Contains(endpoint, "aliyuncs") {
		authorization = "Authentication" // aliyun token header
	}

	exporter, err := otlpmetricgrpc.New(ctx,
		otlpmetricgrpc.WithInsecure(),
		otlpmetricgrpc.WithEndpoint(endpoint),
		otlpmetricgrpc.WithHeaders(map[string]string{authorization: traceToken}))
	if err != nil {
		return nil, err
	}
	res, err := resource.New(ctx,
		resource.WithFromEnv(),
		resource.WithProcess(),
		resource.WithHost(),
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
			semconv.DeploymentEnvironmentKey.String(gmode.Mode()),
			semconv.HostNameKey.String(hostIP),
			attribute.String(tracerHostnameTagKey, hostIP),
		),
	)
	if err != nil {
		return nil, err
	}
	// OpenTelemetry provider.
	provider := otelmetric.MustProvider(
		otelmetric.WithReader(metric.NewPeriodicReader(exporter)),
		otelmetric.WithBuiltInMetrics(),
		otelmetric.WithResource(res),
	)
	provider.SetAsGlobal()
	return func() {
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		if err = provider.Shutdown(ctx); err != nil {
			g.Log().Errorf(ctx, "Shutdown metricProvider failed err:%+v", err)
		} else {
			g.Log().Debug(ctx, "Shutdown metricProvider success")
		}
	}, nil
}
