package main

import (
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	helpers "github.com/cbc02009/container-images/tests"
)

// The image serves the CollectorVision web scanner as static files: the pinned
// upstream sources with the release-hosted model/catalog bundle unpacked over
// them. Detection, embedding and catalog search all run in the browser, so the
// image's whole contract is delivery — the page, the ES-module workers and the
// model files. Recognition accuracy itself is a browser-side concern and is
// verified against the deployed app, not here.
func TestCollectorVision(t *testing.T) {
	image := helpers.GetTestImage("collectorvision:1.0.0")

	ctr := helpers.RequireHTTPEndpoint(t, image, helpers.HTTPTestConfig{Port: "8080"}, nil)

	endpoint, err := ctr.PortEndpoint(t.Context(), "8080", "http")
	require.NoError(t, err)

	client := &http.Client{Timeout: 30 * time.Second}
	get := func(path string) (*http.Response, string) {
		t.Helper()
		resp, err := client.Get(endpoint + path)
		require.NoError(t, err)
		body, readErr := io.ReadAll(resp.Body)
		require.NoError(t, readErr)
		require.NoError(t, resp.Body.Close())
		return resp, string(body)
	}

	// The index must carry the stamped build ID: the service worker and the
	// ?v= asset URLs depend on it to avoid pairing a new deployment with stale
	// cached modules.
	resp, index := get("/")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, index, "CollectorVision Web Scanner")
	require.NotContains(t, index, "__BUILD_ID__")

	// The recognition worker is loaded as an ES module; served as
	// application/octet-stream the browser refuses it and the scanner never
	// starts.
	workerResp, _ := get("/scanner.worker.mjs")
	require.Equal(t, http.StatusOK, workerResp.StatusCode)
	require.Contains(t, workerResp.Header.Get("Content-Type"), "javascript",
		"scanner.worker.mjs must be served as JavaScript")

	// The model bundle really is in the image — the corner detector is the
	// first model the capture pipeline runs.
	modelResp, detector := get("/assets/models/detector.onnx")
	require.Equal(t, http.StatusOK, modelResp.StatusCode)
	require.Greater(t, len(detector), 1<<20, "detector.onnx should be a multi-megabyte ONNX model")
}
