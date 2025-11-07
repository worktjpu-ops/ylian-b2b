package wechat

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func defaultTransportFormatter(_ string, r *http.Request) string {
	return r.URL.Scheme + "://" + r.Host + r.URL.Path
}

var myTransport = otelhttp.NewTransport(nil,
	otelhttp.WithMessageEvents(otelhttp.ReadEvents, otelhttp.WriteEvents),
	otelhttp.WithSpanNameFormatter(defaultTransportFormatter),
	otelhttp.WithServerName("WechatServer"),
)
