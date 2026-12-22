package constants

import (
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var (
	appLayer string = "app.layer"

	TraceAttrCache        trace.SpanStartEventOption = trace.WithAttributes(attribute.String(appLayer, "cache"))
	TraceAttrChannelEmail trace.SpanStartEventOption = trace.WithAttributes(attribute.String(appLayer, "channel.email"))
	TraceAttrClient       trace.SpanStartEventOption = trace.WithAttributes(attribute.String(appLayer, "client"))
	TraceAttrDatabase     trace.SpanStartEventOption = trace.WithAttributes(attribute.String(appLayer, "database"))
	TraceAttrDispatcher   trace.SpanStartEventOption = trace.WithAttributes(attribute.String(appLayer, "dispatcher"))
	TraceAttrOAuth        trace.SpanStartEventOption = trace.WithAttributes(attribute.String(appLayer, "oauth"))
	TraceAttrPublisher    trace.SpanStartEventOption = trace.WithAttributes(attribute.String(appLayer, "publisher"))
	TraceAttrSubscriber   trace.SpanStartEventOption = trace.WithAttributes(attribute.String(appLayer, "subscriber"))
	TraceAttrUsecase      trace.SpanStartEventOption = trace.WithAttributes(attribute.String(appLayer, "usecase"))
)
