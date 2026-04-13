package translator

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
)

type DeepLRequest struct {
	Text       []string `json:"text"`
	TargetLang string   `json:"target_lang"`
}

type DeepL struct {
	apiKey  string
	baseURL string
}

type DeepLResponse struct {
	Translations []struct {
		Text string `json:"text"`
	} `json:"translations"`
}

func NewDeepL(apiKey string) *DeepL {
	return &DeepL{
		apiKey:  apiKey,
		baseURL: "https://api-free.deepl.com/v2/translate",
	}
}

func (d *DeepL) Translate(text, targetLang string) (string, error) {
	log.Printf("DeepL.Translate: text=%q targetLang=%q", text, targetLang)

	reqBody := DeepLRequest{
		Text:       []string{text},
		TargetLang: targetLang,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		log.Printf("DeepL.Translate: marshal error: %v", err)
		return "", err
	}
	log.Printf("DeepL.Translate: request body: %s", string(body))

	req, err := http.NewRequest(http.MethodPost, d.baseURL, bytes.NewReader(body))
	if err != nil {
		log.Printf("DeepL.Translate: request creation error: %v", err)
		return "", err
	}

	req.Header.Set("Authorization", "DeepL-Auth-Key "+d.apiKey)
	req.Header.Set("Content-Type", "application/json")

	log.Printf("DeepL.Translate: sending request to %s", d.baseURL)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("DeepL.Translate: HTTP error: %v", err)
		return "", err
	}
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("DeepL.Translate: read body error: %v", err)
		return "", err
	}
	log.Printf("DeepL.Translate: response status=%d body=%s", resp.StatusCode, string(body))

	if resp.StatusCode != http.StatusOK {
		return "", &APIError{Code: resp.StatusCode, Message: string(body)}
	}

	var result DeepLResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("DeepL.Translate: unmarshal error: %v", err)
		return "", err
	}

	if len(result.Translations) == 0 {
		return "", &APIError{Code: 0, Message: "no translations returned"}
	}

	log.Printf("DeepL.Translate: result=%q", result.Translations[0].Text)
	return result.Translations[0].Text, nil
}

func (d *DeepL) Name() string {
	return "DeepL"
}

type APIError struct {
	Code    int
	Message string
}

func (e *APIError) Error() string {
	return e.Message
}
