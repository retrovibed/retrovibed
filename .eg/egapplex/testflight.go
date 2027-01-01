package egapplex

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/egdaemon/eg/runtime/wasi/eg"
)

const ascapi = "https://api.appstoreconnect.apple.com"

// TestFlight waits for the build identified by version (CFBundleShortVersionString) and build
// (CFBundleVersion) of bundleID to finish App Store Connect processing, then distributes it to
// the named internal TestFlight groups, or to every internal group when no names are given.
// It is the iOS counterpart of android.Deploy on the internal track: the build reaches internal
// testers without a manual step in App Store Connect. Run it after Upload.
//
// keyid, issuerid and key are the same App Store Connect API key passed to AuthKey and Upload;
// key is the decoded contents of the .p8 file.
//
// Export compliance must be declared in Info.plist (ITSAppUsesNonExemptEncryption), otherwise
// the build sits in "Missing Compliance" and cannot be tested until answered manually.
func TestFlight(keyid, issuerid string, key []byte, bundleID, version, build string, groups ...string) eg.OpFn {
	return func(ctx context.Context, _ eg.Op) error {
		c, err := newascclient(keyid, issuerid, key)
		if err != nil {
			return err
		}

		appid, err := c.appid(ctx, bundleID)
		if err != nil {
			return err
		}

		buildid, err := c.awaitbuild(ctx, appid, version, build)
		if err != nil {
			return err
		}

		groupids, err := c.internalgroups(ctx, appid, groups...)
		if err != nil {
			return err
		}

		for _, gid := range groupids {
			if err := c.distribute(ctx, gid, buildid); err != nil {
				return err
			}
		}

		return nil
	}
}

type ascclient struct {
	keyid    string
	issuerid string
	key      *ecdsa.PrivateKey
	http     *http.Client
}

func newascclient(keyid, issuerid string, encoded []byte) (*ascclient, error) {
	block, _ := pem.Decode(encoded)
	if block == nil {
		return nil, errors.New("testflight: auth key is not pem encoded")
	}

	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("testflight: unable to parse auth key: %w", err)
	}

	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("testflight: auth key must be ecdsa, got %T", parsed)
	}

	return &ascclient{
		keyid:    keyid,
		issuerid: issuerid,
		key:      key,
		http:     &http.Client{Transport: &http.Transport{DialContext: dialcontext}, Timeout: time.Minute},
	}, nil
}

// token returns a fresh ES256 JWT for the App Store Connect API, generated per request since
// apple caps their lifetime at 20 minutes and build processing can take longer than that.
func (t *ascclient) token() (string, error) {
	enc := base64.RawURLEncoding
	now := time.Now()

	header, err := json.Marshal(map[string]string{"alg": "ES256", "kid": t.keyid, "typ": "JWT"})
	if err != nil {
		return "", err
	}

	claims, err := json.Marshal(map[string]any{
		"iss": t.issuerid,
		"iat": now.Unix(),
		"exp": now.Add(15 * time.Minute).Unix(),
		"aud": "appstoreconnect-v1",
	})
	if err != nil {
		return "", err
	}

	unsigned := enc.EncodeToString(header) + "." + enc.EncodeToString(claims)
	digest := sha256.Sum256([]byte(unsigned))
	r, s, err := ecdsa.Sign(rand.Reader, t.key, digest[:])
	if err != nil {
		return "", err
	}

	// JWS ES256 signatures are the fixed width concatenation r || s, not ASN.1 DER.
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])

	return unsigned + "." + enc.EncodeToString(sig), nil
}

func (t *ascclient) do(ctx context.Context, method, path string, body any, dst any, accepted ...int) (int, error) {
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		payload = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, ascapi+path, payload)
	if err != nil {
		return 0, err
	}

	tok, err := t.token()
	if err != nil {
		return 0, err
	}

	req.Header.Set("Authorization", "Bearer "+tok)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := t.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("testflight: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, err
	}

	if resp.StatusCode >= 300 && !slices.Contains(accepted, resp.StatusCode) {
		return resp.StatusCode, fmt.Errorf("testflight: %s %s: %s: %s", method, path, resp.Status, raw)
	}

	if dst != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, dst); err != nil {
			return resp.StatusCode, fmt.Errorf("testflight: %s %s: decode: %w", method, path, err)
		}
	}

	return resp.StatusCode, nil
}

type ascresource[T any] struct {
	ID         string `json:"id"`
	Attributes T      `json:"attributes"`
}

type asclist[T any] struct {
	Data []ascresource[T] `json:"data"`
}

func (t *ascclient) appid(ctx context.Context, bundleID string) (string, error) {
	var apps asclist[struct{}]
	q := url.Values{"filter[bundleId]": {bundleID}, "limit": {"1"}}
	if _, err := t.do(ctx, http.MethodGet, "/v1/apps?"+q.Encode(), nil, &apps); err != nil {
		return "", err
	}

	if len(apps.Data) == 0 {
		return "", fmt.Errorf("testflight: no app found for bundle id %s", bundleID)
	}

	return apps.Data[0].ID, nil
}

// awaitbuild polls until the uploaded build is visible and has finished processing. builds can
// take a few minutes to appear after altool returns, and processing usually takes 5-30 minutes.
func (t *ascclient) awaitbuild(ctx context.Context, appid, version, build string) (string, error) {
	type attributes struct {
		ProcessingState string `json:"processingState"`
	}

	q := url.Values{
		"filter[app]":                       {appid},
		"filter[version]":                   {build},
		"filter[preReleaseVersion.version]": {version},
		"limit":                             {"1"},
	}

	ctx, done := context.WithTimeout(ctx, time.Hour)
	defer done()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		var builds asclist[attributes]
		if _, err := t.do(ctx, http.MethodGet, "/v1/builds?"+q.Encode(), nil, &builds); err != nil {
			// transient api errors shouldn't throw away an upload that is still processing.
			log.Println("testflight: build lookup failed, retrying", err)
		} else if len(builds.Data) == 0 {
			log.Printf("testflight: waiting for build %s (%s) to appear", version, build)
		} else {
			b := builds.Data[0]
			switch b.Attributes.ProcessingState {
			case "VALID":
				log.Printf("testflight: build %s (%s) processed: %s", version, build, b.ID)
				return b.ID, nil
			case "FAILED", "INVALID":
				return "", fmt.Errorf("testflight: build %s (%s) processing state %s", version, build, b.Attributes.ProcessingState)
			default:
				log.Printf("testflight: build %s (%s) processing state %s", version, build, b.Attributes.ProcessingState)
			}
		}

		select {
		case <-ctx.Done():
			return "", fmt.Errorf("testflight: waiting for build %s (%s): %w", version, build, ctx.Err())
		case <-ticker.C:
		}
	}
}

func (t *ascclient) internalgroups(ctx context.Context, appid string, names ...string) ([]string, error) {
	type attributes struct {
		Name                 string `json:"name"`
		IsInternalGroup      bool   `json:"isInternalGroup"`
		HasAccessToAllBuilds bool   `json:"hasAccessToAllBuilds"`
	}

	var groups asclist[attributes]
	if _, err := t.do(ctx, http.MethodGet, fmt.Sprintf("/v1/apps/%s/betaGroups?limit=200", appid), nil, &groups); err != nil {
		return nil, err
	}

	matched := 0
	ids := make([]string, 0, len(groups.Data))
	for _, g := range groups.Data {
		if !g.Attributes.IsInternalGroup {
			continue
		}

		if len(names) > 0 && !slices.Contains(names, g.Attributes.Name) {
			continue
		}

		matched++

		// apple rejects manually adding builds to these groups with a 422, they receive every build on their own.
		if g.Attributes.HasAccessToAllBuilds {
			log.Printf("testflight: group %s receives all builds automatically", g.Attributes.Name)
			continue
		}

		ids = append(ids, g.ID)
	}

	if matched == 0 {
		return nil, fmt.Errorf("testflight: no internal beta groups matched %v", names)
	}

	if len(names) > 0 && matched != len(names) {
		return nil, fmt.Errorf("testflight: only matched %d of the internal beta groups %v", matched, names)
	}

	return ids, nil
}

func (t *ascclient) distribute(ctx context.Context, groupid, buildid string) error {
	body := map[string]any{
		"data": []map[string]string{{"type": "builds", "id": buildid}},
	}

	// 409: the group already received the build.
	status, err := t.do(ctx, http.MethodPost, fmt.Sprintf("/v1/betaGroups/%s/relationships/builds", groupid), body, nil, http.StatusConflict)
	if err != nil {
		return err
	}

	if status == http.StatusConflict {
		log.Printf("testflight: build %s already distributed to group %s", buildid, groupid)
		return nil
	}

	log.Printf("testflight: distributed build %s to group %s", buildid, groupid)
	return nil
}
