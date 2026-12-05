package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/amineshx/BSD/cipher"
)

type messageRequest struct {
	Message string `json:"message"`
}

type keyedRequest struct {
	Message        string `json:"message"`
	Key            string `json:"key"`
	OriginalLength *int   `json:"originalLength,omitempty"`
}

type caesarRequest struct {
	Message string `json:"message"`
	Key     int    `json:"key"`
}

type rsaKeyRequest struct {
	P int64 `json:"p"`
	Q int64 `json:"q"`
	E int64 `json:"e"`
}

type rsaEncryptRequest struct {
	Message string `json:"message"`
	N       int64  `json:"n"`
	E       int64  `json:"e"`
}

type rsaDecryptRequest struct {
	Ciphertext []int64 `json:"ciphertext"`
	N          int64   `json:"n"`
	D          int64   `json:"d"`
}

type rsaCrackRequest struct {
	Ciphertext []int64 `json:"ciphertext"`
	N          int64   `json:"n"`
	E          int64   `json:"e"`
}

type rsaDecryptResponse struct {
	Plaintext string `json:"plaintext"`
}

type rsaCrackResponse struct {
	P         int64  `json:"p"`
	Q         int64  `json:"q"`
	N         int64  `json:"n"`
	Phi       int64  `json:"phi"`
	E         int64  `json:"e"`
	D         int64  `json:"d"`
	Plaintext string `json:"plaintext"`
}

type shaTextRequest struct {
	Text string `json:"text"`
}

type shaDigestRequest struct {
	SHA256 string `json:"sha256"`
}

type shaDigestResponse struct {
	SHA256 string `json:"sha256"`
}

type shaCompareResponse struct {
	Identical  bool   `json:"identical"`
	FirstHash  string `json:"firstHash"`
	SecondHash string `json:"secondHash"`
}

type passwordResponse struct {
	Password string `json:"password"`
}

type vigenereBreakRequest struct {
	Message   string `json:"message"`
	KeyLength int    `json:"keyLength"`
}

type vigenereSolveRequest struct {
	Message   string `json:"message"`
	Key       string `json:"key,omitempty"`
	KeyLength *int   `json:"keyLength,omitempty"`
}

type vigenereSolveCandidate struct {
	Key       string `json:"key"`
	KeyLength *int   `json:"keyLength,omitempty"`
	Plaintext string `json:"plaintext"`
}

type vigenereSolveResponse struct {
	Candidates []vigenereSolveCandidate `json:"candidates"`
}

type solveRequest struct {
	Message          string `json:"message"`
	SubstitutionKey  string `json:"substitutionKey"`
	TranspositionKey string `json:"transpositionKey"`
	CaesarKey        *int   `json:"caesarKey,omitempty"`
}

type solveCandidate struct {
	CaesarKey int    `json:"caesarKey"`
	Plaintext string `json:"plaintext"`
}

type solveResponse struct {
	Candidates []solveCandidate `json:"candidates"`
}

type resultResponse struct {
	Result string `json:"result"`
}

type vigenereBreakResponse struct {
	Key       string `json:"key"`
	Plaintext string `json:"plaintext"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func serveHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "use GET"})
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Status string `json:"status"`
	}{Status: "ok"})
}

func docsPath(name string) string {
	candidate := filepath.Join("docs", name)
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}

	current, err := os.Getwd()
	if err != nil {
		return candidate
	}
	for {
		candidate = filepath.Join(current, "docs", name)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	return filepath.Join("docs", name)
}

func serveSwaggerUI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "use GET"})
		return
	}
	page, err := os.ReadFile(docsPath("swagger.html"))
	if err != nil {
		http.Error(w, "Swagger UI page is unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(page)
}

func serveOpenAPISpec(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "use GET"})
		return
	}
	spec, err := os.ReadFile(docsPath("openapi.yaml"))
	if err != nil {
		http.Error(w, "OpenAPI specification is unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(spec)
}

func handleAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "use POST with a JSON request body"})
		return
	}
	if strings.Trim(r.URL.Path, "/") == "api/solve" {
		handleSolve(w, r)
		return
	}
	if strings.Trim(r.URL.Path, "/") == "api/vigenere/break/upload" {
		handleVigenereBreakUpload(w, r)
		return
	}
	if strings.Trim(r.URL.Path, "/") == "api/vigenere/solve/upload" {
		handleVigenereSolveUpload(w, r)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "api" {
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "unknown API endpoint"})
		return
	}
	algorithm, operation := parts[1], parts[2]
	switch algorithm + "/" + operation {
	case "caesar/encrypt", "caesar/decrypt":
		var request caesarRequest
		if !decodeRequest(w, r, &request) {
			return
		}
		var result string
		var err error
		if operation == "encrypt" {
			result, err = cipher.EncryptCaesar(request.Message, request.Key)
		} else {
			result, err = cipher.DecryptCaesar(request.Message, request.Key)
		}
		writeResultOrError(w, result, err)
	case "caesar/bruteforce":
		var request messageRequest
		if !decodeRequest(w, r, &request) {
			return
		}
		candidates, err := cipher.BruteForceCaesar(request.Message)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, candidates)
	case "vigenere/encrypt", "vigenere/decrypt":
		var request keyedRequest
		if !decodeRequest(w, r, &request) {
			return
		}
		var result string
		var err error
		if operation == "encrypt" {
			result, err = cipher.EncryptVigenere(request.Message, request.Key)
		} else {
			result, err = cipher.DecryptVigenere(request.Message, request.Key)
		}
		writeResultOrError(w, result, err)
	case "vigenere/break":
		var request vigenereBreakRequest
		if !decodeRequest(w, r, &request) {
			return
		}
		key, err := cipher.BreakVigenere(request.Message, request.KeyLength)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		plaintext, err := cipher.DecryptVigenere(request.Message, key)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, vigenereBreakResponse{Key: key, Plaintext: plaintext})
	case "vigenere/solve":
		handleVigenereSolve(w, r)
	case "rsa/keygen":
		var request rsaKeyRequest
		if !decodeRequest(w, r, &request) {
			return
		}
		key, err := cipher.GenerateToyRSAKey(request.P, request.Q, request.E)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, key)
	case "rsa/encrypt":
		var request rsaEncryptRequest
		if !decodeRequest(w, r, &request) {
			return
		}
		ciphertext, err := cipher.EncryptRSA(request.Message, request.N, request.E)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, struct {
			Ciphertext []int64 `json:"ciphertext"`
		}{Ciphertext: ciphertext})
	case "rsa/decrypt":
		var request rsaDecryptRequest
		if !decodeRequest(w, r, &request) {
			return
		}
		plaintext, err := cipher.DecryptRSA(request.Ciphertext, request.N, request.D)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, rsaDecryptResponse{Plaintext: plaintext})
	case "rsa/crack":
		var request rsaCrackRequest
		if !decodeRequest(w, r, &request) {
			return
		}
		key, err := cipher.CrackToyRSA(request.N, request.E)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		plaintext, err := cipher.DecryptRSA(request.Ciphertext, key.N, key.D)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, rsaCrackResponse{
			P: key.P, Q: key.Q, N: key.N, Phi: key.Phi, E: key.E, D: key.D, Plaintext: plaintext,
		})
	case "sha256/text":
		var request shaTextRequest
		if !decodeRequest(w, r, &request) {
			return
		}
		writeJSON(w, http.StatusOK, shaDigestResponse{SHA256: cipher.SHA256Text(request.Text)})
	case "sha256/file":
		if !parseSmallMultipart(w, r) {
			return
		}
		defer r.MultipartForm.RemoveAll()
		content, ok := readMultipartField(w, r, "file")
		if !ok {
			return
		}
		writeJSON(w, http.StatusOK, shaDigestResponse{SHA256: cipher.SHA256Bytes(content)})
	case "sha256/compare":
		if !parseSmallMultipart(w, r) {
			return
		}
		defer r.MultipartForm.RemoveAll()
		first, ok := readMultipartField(w, r, "firstFile")
		if !ok {
			return
		}
		second, ok := readMultipartField(w, r, "secondFile")
		if !ok {
			return
		}
		identical, firstHash, secondHash := cipher.CompareSHA256(first, second)
		writeJSON(w, http.StatusOK, shaCompareResponse{
			Identical: identical, FirstHash: firstHash, SecondHash: secondHash,
		})
	case "sha256/bruteforce":
		var request shaDigestRequest
		if !decodeRequest(w, r, &request) {
			return
		}
		password, err := cipher.BruteForceFourLetterPassword(request.SHA256)
		if err != nil {
			writeJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, passwordResponse{Password: password})
	case "substitution/encrypt", "substitution/decrypt", "transposition/encrypt", "transposition/decrypt":
		var request keyedRequest
		if !decodeRequest(w, r, &request) {
			return
		}
		var result string
		var err error
		switch algorithm + "/" + operation {
		case "substitution/encrypt":
			result, err = cipher.EncryptSubstitution(request.Message, request.Key)
		case "substitution/decrypt":
			result, err = cipher.DecryptSubstitution(request.Message, request.Key)
		case "transposition/encrypt":
			result, err = cipher.EncryptTransposition(request.Message, request.Key)
		case "transposition/decrypt":
			if request.OriginalLength == nil {
				result, err = cipher.DecryptTransposition(request.Message, request.Key)
			} else {
				result, err = cipher.DecryptTranspositionWithLength(request.Message, request.Key, *request.OriginalLength)
			}
		}
		writeResultOrError(w, result, err)
	default:
		writeJSON(w, http.StatusNotFound, errorResponse{Error: "unknown API endpoint"})
	}
}

func handleVigenereBreakUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: "multipart request exceeds the 2 MiB limit"})
			return
		}
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid multipart form: " + err.Error()})
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	keyLength, err := strconv.Atoi(r.FormValue("keyLength"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "keyLength must be a positive integer"})
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "a ciphertext text file is required in the 'file' field"})
		return
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "could not read uploaded file"})
		return
	}
	if len(content) > 1<<20 {
		writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: "uploaded file exceeds the 1 MiB limit"})
		return
	}
	key, err := cipher.BreakVigenere(string(content), keyLength)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}
	plaintext, err := cipher.DecryptVigenere(string(content), key)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, vigenereBreakResponse{Key: key, Plaintext: plaintext})
}

func handleVigenereSolveUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: "multipart request exceeds the 2 MiB limit"})
			return
		}
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid multipart form: " + err.Error()})
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "a ciphertext text file is required in the 'file' field"})
		return
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "could not read uploaded file"})
		return
	}
	if len(content) > 1<<20 {
		writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: "uploaded file exceeds the 1 MiB limit"})
		return
	}

	candidates := make([]vigenereSolveCandidate, 0, 9)
	for keyLength := 2; keyLength <= 10; keyLength++ {
		key, err := cipher.BreakVigenere(string(content), keyLength)
		if err != nil {
			continue
		}
		plaintext, err := cipher.DecryptVigenere(string(content), key)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		length := keyLength
		candidates = append(candidates, vigenereSolveCandidate{
			Key:       key,
			KeyLength: &length,
			Plaintext: plaintext,
		})
	}
	if len(candidates) == 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "ciphertext must contain at least 2 letters"})
		return
	}
	writeJSON(w, http.StatusOK, vigenereSolveResponse{Candidates: candidates})
}

func parseSmallMultipart(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 22<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: "multipart request exceeds the 22 MiB limit"})
			return false
		}
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid multipart form: " + err.Error()})
		return false
	}
	if r.MultipartForm == nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "multipart form is required"})
		return false
	}
	return true
}

func readMultipartField(w http.ResponseWriter, r *http.Request, field string) ([]byte, bool) {
	file, _, err := r.FormFile(field)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "a file is required in the '" + field + "' field"})
		return nil, false
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, (10<<20)+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "could not read uploaded file from '" + field + "'"})
		return nil, false
	}
	if len(content) > 10<<20 {
		writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: "each uploaded file must not exceed 10 MiB"})
		return nil, false
	}
	return content, true
}

func handleVigenereSolve(w http.ResponseWriter, r *http.Request) {
	var request vigenereSolveRequest
	if !decodeRequest(w, r, &request) {
		return
	}
	if request.Key != "" && request.KeyLength != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "provide either key or keyLength, not both"})
		return
	}

	candidates := make([]vigenereSolveCandidate, 0, 9)
	if request.Key != "" {
		plaintext, err := cipher.DecryptVigenere(request.Message, request.Key)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		candidates = append(candidates, vigenereSolveCandidate{Key: request.Key, Plaintext: plaintext})
	} else {
		firstLength, lastLength := 2, 10
		if request.KeyLength != nil {
			firstLength, lastLength = *request.KeyLength, *request.KeyLength
		}
		for keyLength := firstLength; keyLength <= lastLength; keyLength++ {
			key, err := cipher.BreakVigenere(request.Message, keyLength)
			if err != nil {
				if request.KeyLength != nil {
					writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
					return
				}
				continue
			}
			plaintext, err := cipher.DecryptVigenere(request.Message, key)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
				return
			}
			length := keyLength
			candidates = append(candidates, vigenereSolveCandidate{
				Key:       key,
				KeyLength: &length,
				Plaintext: plaintext,
			})
		}
	}
	if len(candidates) == 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "ciphertext must contain enough letters for a key length from 2 through 10"})
		return
	}
	writeJSON(w, http.StatusOK, vigenereSolveResponse{Candidates: candidates})
}

func handleSolve(w http.ResponseWriter, r *http.Request) {
	var request solveRequest
	if !decodeRequest(w, r, &request) {
		return
	}
	keys := make([]int, 0, 25)
	if request.CaesarKey != nil {
		keys = append(keys, *request.CaesarKey)
	} else {
		for key := 1; key <= 25; key++ {
			keys = append(keys, key)
		}
	}

	candidates := make([]solveCandidate, 0, len(keys))
	for _, key := range keys {
		withoutCaesar, err := cipher.DecryptCaesar(request.Message, key)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		withoutTransposition, err := cipher.DecryptTransposition(withoutCaesar, request.TranspositionKey)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		plaintext, err := cipher.DecryptSubstitution(withoutTransposition, request.SubstitutionKey)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		candidates = append(candidates, solveCandidate{CaesarKey: key, Plaintext: plaintext})
	}
	writeJSON(w, http.StatusOK, solveResponse{Candidates: candidates})
}

func decodeRequest(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(destination); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid JSON request: " + err.Error()})
		return false
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "request body must contain one JSON object"})
		return false
	}
	return true
}

func writeResultOrError(w http.ResponseWriter, result string, err error) {
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resultResponse{Result: result})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

var (
	// Version is the version of the application, set during build time.
	Version = "dev"
	// BuildTime is the time when the application was built, set during build time.
	BuildTime = "unknown"
	// CommitHash is the git commit hash when the application was built, set during build time.
	CommitHash = "unknown"
)

// PrintVersionInfo prints the version information of the application.
func PrintVersionInfo() {
	_, _ = io.WriteString(os.Stdout, "Version: "+Version+"\n")
	_, _ = io.WriteString(os.Stdout, "Build Time: "+BuildTime+"\n")
	_, _ = io.WriteString(os.Stdout, "Commit Hash: "+CommitHash+"\n")
	_, _ = io.WriteString(os.Stdout, "Go Version: "+runtime.Version()+"\n")
	_, _ = io.WriteString(os.Stdout, "OS/Arch: "+runtime.GOOS+"/"+runtime.GOARCH+"\n")
}

// init initializes the package, printing the version information.
func init() {
	PrintVersionInfo()
}
