package schema_test

import (
	_ "embed"
	"testing"

	"github.com/grafana/dsconfig/schema"
	"github.com/grafana/grafana-plugin-sdk-go/experimental/pluginschema"
	"k8s.io/kube-openapi/pkg/spec3"
)

//go:embed dsconfig.json
var configSchemaJSON []byte

// zipkinSettingsModel mirrors the jsonData keys declared in dsconfig.json for
// conformance testing. The backend delegates HTTP/TLS/proxy settings directly
// to settings.HTTPClientOptions and does not unmarshal jsonData into a struct.
type zipkinSettingsModel struct {
	// Read by the Grafana server, not by the plugin SDK or the backend.
	KeepCookies   []string `json:"keepCookies"`
	OAuthPassThru bool     `json:"oauthPassThru"`

	// Read by the plugin SDK HTTP client via settings.HTTPClientOptions.
	Timeout                float64 `json:"timeout"`
	TLSAuth                bool    `json:"tlsAuth"`
	TLSAuthWithCACert      bool    `json:"tlsAuthWithCACert"`
	TLSSkipVerify          bool    `json:"tlsSkipVerify"`
	ServerName             string  `json:"serverName"`
	EnableSecureSocksProxy bool    `json:"enableSecureSocksProxy"`

	// Frontend-only; the backend never reads them.
	TracesToLogsV2  map[string]any `json:"tracesToLogsV2"`
	TracesToLogs    map[string]any `json:"tracesToLogs"`
	TracesToMetrics map[string]any `json:"tracesToMetrics"`
	NodeGraph       map[string]any `json:"nodeGraph"`
	SpanBar         map[string]any `json:"spanBar"`
}

func settingsExamples() *pluginschema.SettingsExamples {
	return &pluginschema.SettingsExamples{
		Examples: map[string]*spec3.Example{
			"noAuth": {
				ExampleProps: spec3.ExampleProps{
					Summary:     "Basic Zipkin instance without authentication",
					Description: "Connects to a local Zipkin server with Node Graph and Span Bar duration enabled.",
					Value: map[string]any{
						"apiVersion": "datasource.grafana.app/v0alpha1",
						"kind":       "DataSource",
						"metadata": map[string]any{
							"name": "zipkin-local",
						},
						"spec": map[string]any{
							"url": "http://localhost:9411",
							"jsonData": map[string]any{
								"nodeGraph": map[string]any{
									"enabled": true,
								},
								"spanBar": map[string]any{
									"type": "Duration",
								},
							},
						},
					},
				},
			},
			"basicAuthWithTLS": {
				ExampleProps: spec3.ExampleProps{
					Summary:     "Zipkin with HTTP Basic authentication and self-signed CA certificate",
					Description: "Connects to a Zipkin server over HTTPS using Basic auth, a custom CA certificate, a 30-second timeout, and Trace to Logs linking.",
					Value: map[string]any{
						"apiVersion": "datasource.grafana.app/v0alpha1",
						"kind":       "DataSource",
						"metadata": map[string]any{
							"name": "zipkin-prod",
						},
						"spec": map[string]any{
							"url":           "https://zipkin.example.com:9411",
							"basicAuth":     true,
							"basicAuthUser": "zipkin-reader",
							"jsonData": map[string]any{
								"tlsAuthWithCACert": true,
								"timeout":           30,
								"tracesToLogsV2": map[string]any{
									"datasourceUid":   "loki",
									"filterByTraceID": true,
									"filterBySpanID":  false,
								},
							},
						},
						"secure": map[string]any{
							"basicAuthPassword": map[string]any{
								"create": "your-password",
							},
							"tlsCACert": map[string]any{
								"create": "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----",
							},
						},
					},
				},
			},
			"mtls": {
				ExampleProps: spec3.ExampleProps{
					Summary:     "Zipkin with mutual TLS (mTLS) client authentication",
					Description: "Connects to a Zipkin server over HTTPS using TLS client certificate authentication and server name verification.",
					Value: map[string]any{
						"apiVersion": "datasource.grafana.app/v0alpha1",
						"kind":       "DataSource",
						"metadata": map[string]any{
							"name": "zipkin-mtls",
						},
						"spec": map[string]any{
							"url": "https://zipkin.example.com:9411",
							"jsonData": map[string]any{
								"tlsAuth":    true,
								"serverName": "zipkin.example.com",
							},
						},
						"secure": map[string]any{
							"tlsClientCert": map[string]any{
								"create": "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----",
							},
							"tlsClientKey": map[string]any{
								"create": "-----BEGIN PRIVATE KEY-----\n...\n-----END PRIVATE KEY-----",
							},
						},
					},
				},
			},
		},
	}
}

//go:generate go test -run TestPlugin -args -generateArtifacts
func TestPlugin(t *testing.T) {
	schema.RunPluginTests(t, schema.PluginUnderTest{
		ID:                "zipkin",
		ConfigSchemaJSON:  configSchemaJSON,
		SettingsJSONModel: zipkinSettingsModel{},
		SecureKeys:        []string{"basicAuthPassword", "tlsCACert", "tlsClientCert", "tlsClientKey"},
		SettingsExamples:  settingsExamples(),
	})
}
