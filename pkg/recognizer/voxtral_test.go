package recognizer

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/wav"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestVoxtralRecognizer returns a recognizer that calls the given handler instead of the Mistral API.
func newTestVoxtralRecognizer(t *testing.T, handler http.HandlerFunc) Recognizer {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	r := NewVoxtralMiniAPIRecognizer("test-key", "Thunderhead", WithLocations([]string{"Kutaisi", "Senaki, North"}))
	voxtral, ok := r.(*voxtralRecognizer)
	require.True(t, ok)
	voxtral.url = server.URL
	return voxtral
}

func TestVoxtralRecognizer(t *testing.T) {
	t.Parallel()
	sample := make([]float32, 16000)
	recognizer := newTestVoxtralRecognizer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
		if !assert.NoError(t, r.ParseMultipartForm(1<<20)) { //nolint: gosec // The request comes from the recognizer under test
			return
		}
		assert.Equal(t, []string{"voxtral-mini-transcribe-3-0"}, r.MultipartForm.Value["model"])
		assert.Equal(t, []string{"en"}, r.MultipartForm.Value["language"])
		contextBias := r.MultipartForm.Value["context_bias"]
		for _, phrase := range []string{"ANYFACE", "Thunderhead", "BOGEY DOPE", "Kutaisi", "Senaki, North"} {
			assert.Contains(t, contextBias, phrase)
		}

		file, _, err := r.FormFile("file")
		if !assert.NoError(t, err) {
			return
		}
		data, err := io.ReadAll(file)
		assert.NoError(t, err)
		streamer, format, err := wav.Decode(bytes.NewReader(data))
		if !assert.NoError(t, err) {
			return
		}
		assert.Equal(t, beep.SampleRate(16000), format.SampleRate)
		assert.Equal(t, 1, format.NumChannels)
		assert.Equal(t, len(sample), streamer.Len())

		_, err = io.WriteString(w, `{"model":"voxtral-mini-transcribe-3-0","text":"Thunderhead, Eagle 1, picture.","language":null,"segments":[]}`)
		assert.NoError(t, err)
	})

	text, err := recognizer.Recognize(t.Context(), sample, false)
	require.NoError(t, err)
	assert.Equal(t, "Thunderhead, Eagle 1, picture.", text)
}

func TestVoxtralRecognizerReturnsAPIError(t *testing.T) {
	t.Parallel()
	recognizer := newTestVoxtralRecognizer(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "invalid key", http.StatusUnauthorized)
	})

	_, err := recognizer.Recognize(t.Context(), make([]float32, 16000), false)
	require.ErrorContains(t, err, "401")
	require.ErrorContains(t, err, "invalid key")
}
