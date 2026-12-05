package api

import (
	"slices"
	"testing"

	collector "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	common "go.opentelemetry.io/proto/otlp/common/v1"
	spans "go.opentelemetry.io/proto/otlp/trace/v1"
)

func span(session string) *spans.Span {
	return &spans.Span{Attributes: []*common.KeyValue{
		{Key: "session.id", Value: &common.AnyValue{Value: &common.AnyValue_StringValue{StringValue: session}}},
		{Key: "user.id", Value: &common.AnyValue{Value: &common.AnyValue_StringValue{StringValue: "someone-else"}}},
	}}
}

func TestWithholdDropsTheSpansOfWithheldSessions(t *testing.T) {
	request := &collector.ExportTraceServiceRequest{ResourceSpans: []*spans.ResourceSpans{
		{ScopeSpans: []*spans.ScopeSpans{{Spans: []*spans.Span{span("kept"), span("secret")}}}},
		{ScopeSpans: []*spans.ScopeSpans{{Spans: []*spans.Span{span("secret")}}}},
	}}
	sessions := stamp(request, "member-1")
	if !slices.Equal(sessions, []string{"kept", "secret"}) {
		t.Fatalf("sessions = %v", sessions)
	}
	if left := withhold(request, sessions, []string{"secret"}); !slices.Equal(left, []string{"kept"}) {
		t.Fatalf("left = %v", left)
	}
	if len(request.ResourceSpans) != 1 || len(request.ResourceSpans[0].ScopeSpans[0].Spans) != 1 {
		t.Fatalf("spans left = %v", request.ResourceSpans)
	}
	attributes := request.ResourceSpans[0].ScopeSpans[0].Spans[0].Attributes
	owner := attributes[len(attributes)-1]
	if owner.Key != identity || owner.GetValue().GetStringValue() != "member-1" || len(attributes) != 2 {
		t.Fatalf("attributes = %v", attributes)
	}
	withhold(request, []string{"kept"}, []string{"kept"})
	if len(request.ResourceSpans) != 0 {
		t.Fatalf("spans left = %v", request.ResourceSpans)
	}
}
