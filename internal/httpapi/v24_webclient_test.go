package httpapi

// V24 regression (2026-12-15, U-14 official web-client campaign, official
// 2.11.5.2 lab evidence): /hi and /hello answer 400 Bad Request (Date +
// Connection: Close, no body — a distinct byte shape from the minimal 400)
// when the ?guid= query parameter is PRESENT but not UUID-shaped, including
// the empty value "?guid="; nocache is NOT validated and absent parameters
// are fine. Uppercase hex is accepted. A WS upgrade without a User-Agent
// header is dropped during the handshake (no response), never the minimal
// 500 that every other no-UA request answers.
import (
	"strings"
	"testing"
)

const v24UUID = "6f1f4a33-1111-2222-3333-444455556666"

func TestV24HelloGuidValidation(t *testing.T) {
	cases := []struct {
		name   string
		target string
		want   string // response prefix
	}{
		{"non-uuid guid", "/hello?guid=x&nocache=" + v24UUID, "HTTP/1.1 400 Bad Request\r\nDate: "},
		{"non-uuid guid on /hi", "/hi?guid=x", "HTTP/1.1 400 Bad Request\r\nDate: "},
		{"empty guid value", "/hello?guid=", "HTTP/1.1 400 Bad Request\r\nDate: "},
		{"valid guid", "/hello?guid=" + v24UUID + "&nocache=x", "HTTP/1.1 200 OK"},
		{"uppercase uuid guid", "/hello?guid=" + strings.ToUpper(v24UUID), "HTTP/1.1 200 OK"},
		{"no params", "/hello", "HTTP/1.1 200 OK"},
		{"nocache not validated", "/hello?guid=" + v24UUID + "&nocache=garbage", "HTTP/1.1 200 OK"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := roundtrip(t, baseOpts(), "GET "+tc.target+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
			if !strings.HasPrefix(res, tc.want) {
				t.Fatalf("want prefix %q; got %q", tc.want, res[:min(len(res), 120)])
			}
			if strings.HasPrefix(tc.want, "400") {
				// the guid 400 carries Date + Connection: Close and NO body,
				// no security headers, no CORS (verified byte shape)
				if !strings.Contains(res, "\r\nConnection: Close\r\n\r\n") {
					t.Fatalf("guid-400 shape must be Date + Connection: Close with no body; got %q", res[:min(len(res), 160)])
				}
				if strings.Contains(res, "Access-Control-Allow-Origin") || strings.Contains(res, "X-Frame-Options") {
					t.Fatalf("guid-400 must not carry CORS/security headers; got %q", res[:min(len(res), 160)])
				}
			}
		})
	}
}

func TestV24WSUpgradeNoUserAgentDropped(t *testing.T) {
	// a WS upgrade WITHOUT a User-Agent: dropped during the handshake —
	// NO response bytes at all (not the minimal 500 of the plain no-UA lane)
	res := roundtrip(t, baseOpts(), "GET /ws HTTP/1.1\r\nHost: localhost\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Version: 13\r\n\r\n")
	if res != "" {
		t.Fatalf("no-UA WS upgrade must be silently dropped (no bytes); got %q", res[:min(len(res), 120)])
	}
}

func TestV24UploadPreflightAndGuidGate(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			// the EXACT engine preflight: without Allow-Methods/Allow-Headers
			// the browser refuses the upload POST (HeaderDisallowedByPreflight)
			"engine preflight shape",
			"OPTIONS /upload?guid=" + v24UUID + " HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nOrigin: https://www.speedtest.net\r\nAccess-Control-Request-Method: POST\r\nAccess-Control-Request-Headers: content-type\r\nConnection: close\r\n\r\n",
			"HTTP/1.1 200 OK",
		},
		{
			"non-uuid guid on OPTIONS /upload -> guid-400",
			"OPTIONS /upload?guid=x HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n",
			"HTTP/1.1 400 Bad Request\r\nDate: ",
		},
		{
			"non-uuid guid on POST /upload -> guid-400",
			"POST /upload?guid=x HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Type: application/octet-stream\r\nContent-Length: 4\r\nConnection: close\r\n\r\nABCD",
			"HTTP/1.1 400 Bad Request\r\nDate: ",
		},
		{
			"non-uuid guid on legacy /speedtest/upload.php -> guid-400",
			"POST /speedtest/upload.php?guid=x HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nContent-Type: application/octet-stream\r\nContent-Length: 4\r\nConnection: close\r\n\r\nABCD",
			"HTTP/1.1 400 Bad Request\r\nDate: ",
		},
		{
			// GET lanes answer "OPTIONS, GET" (the requested method is NOT echoed)
			"preflight on a GET lane",
			"OPTIONS /getip HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nOrigin: https://www.speedtest.net\r\nAccess-Control-Request-Method: POST\r\nAccess-Control-Request-Headers: content-type\r\nConnection: close\r\n\r\n",
			"HTTP/1.1 200 OK",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := roundtrip(t, baseOpts(), tc.raw)
			if !strings.HasPrefix(res, tc.want) {
				t.Fatalf("want prefix %q; got %q", tc.want, res[:min(len(res), 140)])
			}
		})
	}

	// the exact preflight acknowledgement bytes on the upload lane
	res := roundtrip(t, baseOpts(),
		"OPTIONS /upload?guid="+v24UUID+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nOrigin: https://www.speedtest.net\r\nAccess-Control-Request-Method: POST\r\nAccess-Control-Request-Headers: content-type\r\nConnection: close\r\n\r\n")
	for _, want := range []string{
		"Access-Control-Allow-Methods: OPTIONS, POST\r\n",
		"Access-Control-Allow-Headers: content-type\r\n",
		"Access-Control-Allow-Origin: https://www.speedtest.net\r\n",
	} {
		if !strings.Contains(res, want) {
			t.Fatalf("preflight answer missing %q; got %q", want, res[:min(len(res), 400)])
		}
	}
	// official header ORDER: Allow-Methods/Allow-Headers BEFORE Allow-Origin
	am := strings.Index(res, "Access-Control-Allow-Methods")
	ao := strings.Index(res, "Access-Control-Allow-Origin")
	if am < 0 || ao < 0 || am > ao {
		t.Fatalf("preflight lines must precede the Origin block; got %q", res[:min(len(res), 400)])
	}

	// the Allow-Headers value is a VERBATIM echo (case preserved)
	res = roundtrip(t, baseOpts(),
		"OPTIONS /upload?guid="+v24UUID+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nAccess-Control-Request-Method: POST\r\nAccess-Control-Request-Headers: Content-Type\r\nConnection: close\r\n\r\n")
	if !strings.Contains(res, "Access-Control-Allow-Headers: Content-Type\r\n") {
		t.Fatalf("Allow-Headers must echo the requested value verbatim; got %q", res[:min(len(res), 400)])
	}
	// no ACRM/ACRH -> no preflight acknowledgement lines
	res = roundtrip(t, baseOpts(),
		"OPTIONS /upload?guid="+v24UUID+" HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
	if strings.Contains(res, "Access-Control-Allow-Methods") || strings.Contains(res, "Access-Control-Allow-Headers") {
		t.Fatalf("plain OPTIONS (no preflight headers) must not carry Allow-* lines; got %q", res[:min(len(res), 400)])
	}
}
