package recognizer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"slices"

	"github.com/rs/zerolog/log"
)

const (
	mistralTranscriptionsURL = "https://api.mistral.ai/v1/audio/transcriptions"
	// voxtralMiniModel is pinned to a specific version because Mistral may change the behavior and pricing of model
	// aliases. See https://docs.mistral.ai/inference/model-lifecycle
	voxtralMiniModel = "voxtral-mini-transcribe-3-0"
	// maxErrorBodySize limits how much of an API error response is included in an error message.
	maxErrorBodySize = 1024
)

type voxtralRecognizer struct {
	callsign string
	apiKey   string
	// url is a field so that tests can replace the Mistral API with a local server.
	url string
	recognizerOptions
}

var _ Recognizer = &voxtralRecognizer{}

// NewVoxtralMiniAPIRecognizer creates a new recognizer using Mistral's hosted Voxtral Mini Transcribe model.
func NewVoxtralMiniAPIRecognizer(apiKey, callsign string, opts ...Option) Recognizer {
	r := &voxtralRecognizer{
		callsign: callsign,
		apiKey:   apiKey,
		url:      mistralTranscriptionsURL,
	}
	for _, opt := range opts {
		opt(&r.recognizerOptions)
	}
	return r
}

// Recognize implements [Recognizer.Recognize] using Mistral's audio transcription API.
// See https://docs.mistral.ai/studio/audio/speech-to-text/transcribe-files
func (r *voxtralRecognizer) Recognize(ctx context.Context, sample []float32, _ bool) (string, error) {
	log.Debug().Msg("creating WAV from sample")
	audio, err := createWAV(sample)
	if err != nil {
		return "", fmt.Errorf("error creating WAV: %w", err)
	}

	body, contentType, err := r.createForm(audio)
	if err != nil {
		return "", fmt.Errorf("error creating Mistral transcription form: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, r.url, body)
	if err != nil {
		return "", fmt.Errorf("error creating Mistral transcription request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+r.apiKey)
	request.Header.Set("Content-Type", contentType)

	log.Info().Str("model", voxtralMiniModel).Msg("calling Mistral audio transcription API")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("error calling Mistral transcription API: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		message, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBodySize))
		return "", fmt.Errorf("unexpected response from Mistral transcription API: status %s: %s", response.Status, message)
	}

	var transcription struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(response.Body).Decode(&transcription); err != nil {
		return "", fmt.Errorf("error decoding Mistral transcription response: %w", err)
	}
	return transcription.Text, nil
}

// createForm returns the multipart form for a transcription request, and the form's content type.
func (r *voxtralRecognizer) createForm(audio io.Reader) (*bytes.Buffer, string, error) {
	body := new(bytes.Buffer)
	form := multipart.NewWriter(body)

	if err := form.WriteField("model", voxtralMiniModel); err != nil {
		return nil, "", err
	}
	if err := form.WriteField("language", "en"); err != nil {
		return nil, "", err
	}
	for _, phrase := range r.contextBias() {
		if err := form.WriteField("context_bias", phrase); err != nil {
			return nil, "", err
		}
	}
	file, err := form.CreateFormFile("file", "audio.wav")
	if err != nil {
		return nil, "", err
	}
	if _, err := io.Copy(file, audio); err != nil {
		return nil, "", err
	}
	if err := form.Close(); err != nil {
		return nil, "", err
	}
	return body, form.FormDataContentType(), nil
}

// contextBias returns words and phrases that players are likely to say. Voxtral uses these instead of a Whisper-style
// prompt. See https://docs.mistral.ai/studio/audio/speech-to-text/bias-context-and-vocabulary
func (r *voxtralRecognizer) contextBias() []string {
	phrases := []string{
		"ANYFACE",
		r.callsign,
		"RADIO CHECK",
		"ALPHA CHECK",
		"BOGEY DOPE",
		"PICTURE",
		"DECLARE",
		"SNAPLOCK",
		"SPIKED",
		"STROBE",
		"VECTOR",
		"BULLSEYE",
		"BRAA",
	}
	return slices.Concat(phrases, r.locations)
}
