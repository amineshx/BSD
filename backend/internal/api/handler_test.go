package api

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPIEndpoints(t *testing.T) {
	tests := []struct {
		path string
		body string
		want string
	}{
		{"/api/caesar/encrypt", `{"message":"BONJOUR","key":3}`, `{"result":"ERQMRXU"}`},
		{"/api/vigenere/encrypt", `{"message":"ATTAQUE A L'AUBE","key":"CLE"}`, `{"result":"CEXCBYG L P'CFFG"}`},
		{"/api/vigenere/decrypt", `{"message":"CEXCBYG L P'CFFG","key":"CLE"}`, `{"result":"ATTAQUE A L'AUBE"}`},
		{"/api/substitution/encrypt", `{"message":"ATTAQUE","key":"QWERTYUIOPASDFGHJKLZXCVBNM"}`, `{"result":"QZZQJXT"}`},
		{"/api/transposition/encrypt", `{"message":"RENDEZVOUSAMIDI","key":"PORTE"}`, `{"result":"ESIEVMRZANOIDUD"}`},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			response := httptest.NewRecorder()
			NewRouter().ServeHTTP(response, request)
			if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), tt.want) {
				t.Fatalf("response = %d %s, want 200 containing %s", response.Code, response.Body.String(), tt.want)
			}
		})
	}
}

func TestTP3RSAAndSHA256Endpoints(t *testing.T) {
	tests := []struct {
		path string
		body string
		want []string
	}{
		{"/api/rsa/keygen", `{"p":5,"q":11,"e":3}`, []string{`"n":55`, `"phi":40`, `"d":27`}},
		{"/api/rsa/encrypt", `{"message":"BSD","n":55,"e":3}`, []string{`"ciphertext":[1,2,27]`}},
		{"/api/rsa/decrypt", `{"ciphertext":[2597,1443,5445,478,933,5382,2597,4370],"n":8777,"d":3533}`, []string{`"plaintext":"MXLOZPMY"`}},
		{"/api/rsa/crack", `{"n":6887,"e":19,"ciphertext":[761,1084,1084,876,6714,5313,1967,2031]}`, []string{`"p":71`, `"q":97`, `"e":19`, `"d":5659`, `"plaintext":"XKKCPWIG"`}},
		{"/api/sha256/text", `{"text":"abc"}`, []string{`ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad`}},
		{"/api/sha256/bruteforce", `{"sha256":"65ce8432efe23ab9227869daae21058793f70fa7672ce9ebed2b79fcce5fd7e7"}`, []string{`"password":"GYIV"`}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body))
			response := httptest.NewRecorder()
			NewRouter().ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("response = %d %s", response.Code, response.Body.String())
			}
			for _, want := range tt.want {
				if !strings.Contains(response.Body.String(), want) {
					t.Errorf("response %s does not contain %s", response.Body.String(), want)
				}
			}
		})
	}
}

func TestSHA256FileUploadAndCompareEndpoints(t *testing.T) {
	makeUpload := func(path string, fields map[string]string) *httptest.ResponseRecorder {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		for field, content := range fields {
			part, err := writer.CreateFormFile(field, field+".txt")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write([]byte(content)); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(http.MethodPost, path, &body)
		request.Header.Set("Content-Type", writer.FormDataContentType())
		response := httptest.NewRecorder()
		NewRouter().ServeHTTP(response, request)
		return response
	}

	fileResponse := makeUpload("/api/sha256/file", map[string]string{"file": "abc"})
	if fileResponse.Code != http.StatusOK || !strings.Contains(fileResponse.Body.String(), "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad") {
		t.Fatalf("file hash response = %d %s", fileResponse.Code, fileResponse.Body.String())
	}
	compareResponse := makeUpload("/api/sha256/compare", map[string]string{"firstFile": "same", "secondFile": "same"})
	if compareResponse.Code != http.StatusOK || !strings.Contains(compareResponse.Body.String(), `"identical":true`) {
		t.Fatalf("file comparison response = %d %s", compareResponse.Code, compareResponse.Body.String())
	}
}

func TestVigenereBreakerEndpoint(t *testing.T) {
	body := `{"message":"HSKHSKHSKHSKHSKHSKHSKHSKHSKHSKHSK","keyLength":3}`
	request := httptest.NewRequest(http.MethodPost, "/api/vigenere/break", strings.NewReader(body))
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"key":"DOG"`) || !strings.Contains(response.Body.String(), `"plaintext":"EEEE`) {
		t.Fatalf("breaker response = %d %s, want key DOG and decrypted plaintext", response.Code, response.Body.String())
	}
}

func TestVigenereBreakerUploadEndpoint(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("keyLength", "3"); err != nil {
		t.Fatal(err)
	}
	file, err := writer.CreateFormFile("file", "ciphertext.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("HSKHSKHSKHSKHSKHSK\nHSKHSKHSKHSKHSKHSK")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/vigenere/break/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"key":"DOG"`) || !strings.Contains(response.Body.String(), `"plaintext":"EEEE`) {
		t.Fatalf("upload breaker response = %d %s, want key DOG and decrypted plaintext", response.Code, response.Body.String())
	}
}

func TestVigenereSolveUploadEndpointTriesLengths(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("file", "ciphertext.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("HSKHSKHSKHSKHSKHSKHSKHSKHSKHSKHSK")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/vigenere/solve/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"keyLength":3`) || !strings.Contains(response.Body.String(), `"key":"DOG"`) || !strings.Contains(response.Body.String(), `"plaintext":"EEEE`) {
		t.Fatalf("upload solver response = %d %s, want length-3 DOG candidate and plaintext", response.Code, response.Body.String())
	}
}

func TestVigenereSolverEndpointWithKnownKey(t *testing.T) {
	body := `{"message":"UPLIQTHW","key":"VGYAZX"}`
	request := httptest.NewRequest(http.MethodPost, "/api/vigenere/solve", strings.NewReader(body))
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"plaintext":"ZJNIRWMQ"`) {
		t.Fatalf("solver response = %d %s, want decrypted flag", response.Code, response.Body.String())
	}
}

func TestVigenereSolverEndpointWithKnownLength(t *testing.T) {
	body := `{"message":"HSKHSKHSKHSKHSKHSKHSKHSKHSKHSKHSK","keyLength":3}`
	request := httptest.NewRequest(http.MethodPost, "/api/vigenere/solve", strings.NewReader(body))
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"key":"DOG"`) || !strings.Contains(response.Body.String(), `"plaintext":"EEEE`) {
		t.Fatalf("solver response = %d %s, want key DOG and plaintext", response.Code, response.Body.String())
	}
}

func TestVigenereSolverEndpointTriesUnknownLength(t *testing.T) {
	body := `{"message":"HSKHSKHSKHSKHSKHSKHSKHSKHSKHSKHSK"}`
	request := httptest.NewRequest(http.MethodPost, "/api/vigenere/solve", strings.NewReader(body))
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"keyLength":3`) || !strings.Contains(response.Body.String(), `"key":"DOG"`) {
		t.Fatalf("solver response = %d %s, want length-3 DOG candidate", response.Code, response.Body.String())
	}
}

func TestSolveEndpointBruteForcesCaesarKey(t *testing.T) {
	body := `{"message":"GOACJIPIUE","substitutionKey":"JVYBLAMGESONHUTKZPRDXCQWFI","transpositionKey":"TABLE"}`
	request := httptest.NewRequest(http.MethodPost, "/api/solve", strings.NewReader(body))
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"caesarKey":11`) || !strings.Contains(response.Body.String(), `"plaintext":"ABRICOTS"`) {
		t.Fatalf("solve response does not include expected candidate: %s", response.Body.String())
	}
	if strings.Count(response.Body.String(), `"caesarKey":`) != 25 {
		t.Fatalf("solve should return 25 Caesar candidates; response: %s", response.Body.String())
	}
}

func TestSolveEndpointAcceptsKnownCaesarKey(t *testing.T) {
	body := `{"message":"GOACJIPIUE","substitutionKey":"JVYBLAMGESONHUTKZPRDXCQWFI","transpositionKey":"TABLE","caesarKey":11}`
	request := httptest.NewRequest(http.MethodPost, "/api/solve", strings.NewReader(body))
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"plaintext":"ABRICOTS"`) {
		t.Fatalf("solve response = %d %s", response.Code, response.Body.String())
	}
	if strings.Count(response.Body.String(), `"caesarKey":`) != 1 {
		t.Fatalf("expected one candidate when caesarKey is given; response: %s", response.Body.String())
	}
}

func TestAPIRejectsNonPost(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/caesar/encrypt", nil)
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}

func TestSwaggerDocumentationRoutes(t *testing.T) {
	tests := []struct {
		path        string
		contentType string
		contains    string
	}{
		{"/docs/", "text/html", "SwaggerUIBundle"},
		{"/openapi.yaml", "application/yaml", "/api/caesar/encrypt"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			response := httptest.NewRecorder()
			NewRouter().ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			if !strings.HasPrefix(response.Header().Get("Content-Type"), tt.contentType) {
				t.Fatalf("Content-Type = %q, want prefix %q", response.Header().Get("Content-Type"), tt.contentType)
			}
			if !strings.Contains(response.Body.String(), tt.contains) {
				t.Fatalf("documentation response does not contain %q", tt.contains)
			}
		})
	}
}

func TestSwaggerDocumentsTP3ChallengeEndpointsAndExamples(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil)
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("OpenAPI status = %d", response.Code)
	}
	for _, expected := range []string{
		"TP3 Flag RSA",
		"TP3 Flag casse RSA",
		"TP3 Bonus",
		"plaintext: MXLOZPMY",
		"plaintext: XKKCPWIG",
		"password: GYIV",
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("OpenAPI spec missing %q", expected)
		}
	}
}

func TestHealthEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"status":"ok"`) {
		t.Fatalf("health response = %d %s, want 200 with status ok", response.Code, response.Body.String())
	}
}

func TestCORSSecurityHeadersAndRateLimit(t *testing.T) {
	t.Setenv("CORS_ORIGINS", "https://example.com")
	t.Setenv("RATE_LIMIT_PER_MINUTE", "2")
	router := NewRouter()

	for i := 0; i < 2; i++ {
		request := httptest.NewRequest(http.MethodGet, "/health", nil)
		request.Header.Set("Origin", "https://example.com")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("request %d status = %d, want %d", i+1, response.Code, http.StatusOK)
		}
		if response.Header().Get("Access-Control-Allow-Origin") != "https://example.com" {
			t.Fatalf("missing CORS allow-origin header: %v", response.Header())
		}
		if response.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("missing security headers: %v", response.Header())
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	request.Header.Set("Origin", "https://example.com")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("rate-limited status = %d, want %d", response.Code, http.StatusTooManyRequests)
	}
}

func TestCORSPreflight(t *testing.T) {
	t.Setenv("CORS_ORIGINS", "https://example.com")
	request := httptest.NewRequest(http.MethodOptions, "/api/caesar/encrypt", nil)
	request.Header.Set("Origin", "https://example.com")
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want %d", response.Code, http.StatusNoContent)
	}
}

func TestCORSRejectsDisallowedOrigin(t *testing.T) {
	t.Setenv("CORS_ORIGINS", "https://example.com")
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	request.Header.Set("Origin", "https://attacker.example")
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want normal response because disallowed origins are filtered by CORS", response.Code)
	}
	if response.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("disallowed origin unexpectedly allowed: %q", response.Header().Get("Access-Control-Allow-Origin"))
	}
}
