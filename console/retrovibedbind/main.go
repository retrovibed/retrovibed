package main

import (
	"C"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
	"unsafe"

	"github.com/retrovibed/retrovibed/retroapi/authn"
	"github.com/retrovibed/retrovibed/retroapi/env"
	"github.com/retrovibed/retrovibed/retroapi/envfile"
	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/netmonx"
	"github.com/retrovibed/retrovibed/retroapi/userx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdglobalmain"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdmeta"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/meta/identityssh"
	"golang.org/x/oauth2"

	"github.com/retrovibed/retrovibed/shallows/meta"
	"github.com/retrovibed/retrovibed/shallows/retrovibedbindx"
)
import "sync"

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func userHomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Println("unable to determine home directory", err)
	}
	return home
}

//export fault
func fault(code C.int) {
	os.Exit(int(code))
}

//export build_version
func build_version() *C.char {
	version, err := cmdopts.BuildVersion()
	if err != nil {
		log.Println(err)
	}
	return C.CString(version)
}

// the deeppool host this build talks to, the same one deeppool_oauth2_bearer mints tokens against.
//
//export deeppool_endpoint
func deeppool_endpoint() *C.char {
	return C.CString(env.Deeppool())
}

//export deeppool_oauth2_bearer
func deeppool_oauth2_bearer() *C.char {
	var (
		err   error
		token *oauth2.Token
	)

	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()

	chttp := &http.Client{
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			TLSClientConfig:       authn.TLSConfig(),
		},
	}

	signer, err := authn.SSHSigner()
	if err != nil {
		log.Println("failed to create oauth2 bearer token", err)
		return C.CString("")
	}

	if token, err = authn.Oauth2Bearer(ctx, signer, chttp, "", authn.UserDisplayName()); err != nil {
		log.Println("failed to create oauth2 bearer token", err)
		return C.CString("")
	}

	return C.CString(token.AccessToken)
}

//export authn_bearer
func authn_bearer() *C.char {
	bearer, err := authn.NewBearer(cmdopts.JWTSecret)
	if err != nil {
		log.Fatalln(err)
	}
	return C.CString(bearer)
}

//export remote_control_listen_token
func remote_control_listen_token() *C.char {
	bearer, err := retrovibedbindx.RemoteControlListenToken()
	if err != nil {
		log.Println("failed to mint remote control listen token", err)
		return C.CString("")
	}
	return C.CString(bearer)
}

//export authn_bearer_host
func authn_bearer_host(hostname *C.char) *C.char {
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	shostname := C.GoString(hostname)
	ctransport := &http.Transport{
		TLSClientConfig: authn.TLSConfig(),
	}
	defaultclient := &http.Client{Transport: ctransport, Timeout: 20 * time.Second}
	defaultclient = authn.RetryClient(defaultclient)

	bearer, err := authn.BearerForHost(ctx, defaultclient, shostname)
	if err != nil {
		log.Println(err)
		return C.CString("")
	}

	return C.CString(bearer.AccessToken)
}

// returns the path of a PEM file holding the certificate hostname (host:port) presents, validated against the
// trust-on-first-use pool, empty on failure.
//
//export tls_certificate
func tls_certificate(hostname *C.char) *C.char {
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()

	path, err := authn.CertificatePath(ctx, C.GoString(hostname))
	if err != nil {
		log.Println(errorsx.Wrap(err, "unable to retrieve certificate"))
		return C.CString("")
	}

	return C.CString(path)
}

//export public_key
func public_key() *C.char {
	encoded, err := os.ReadFile(authn.PublicKeyPath())
	if os.IsNotExist(err) {
		return C.CString("")
	} else if err != nil {
		log.Fatalln(err)
	}

	return C.CString(string(encoded))
}

//export username
func username() *C.char {
	return C.CString(string(cmdglobalmain.Username()))
}

// returns an empty string on success, non empty contains the error.
//
//export unseed
func unseed() *C.char {
	if err := authn.Unseeded(); err != nil {
		return C.CString(err.Error())
	}

	return C.CString("")
}

// returns an empty string on success, non empty contains the error.
//
//export seed
func seed(s *C.char) *C.char {
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()

	db, err := cmdopts.DatabaseMeta(ctx)
	if err != nil {
		log.Println("failed to connect to db", err)
		return C.CString(err.Error())
	}
	defer db.Close()

	id, err := authn.Seeded(ctx, C.GoString(s), false, authn.PrivateKeyPath())
	if err != nil {
		log.Println("failed to seed identity", err)
		return C.CString(err.Error())
	}

	if err = identityssh.InitializeAdmin(ctx, db, id.PublicKey()); err != nil {
		log.Println("unable to import ssh identity", err)
		return C.CString(err.Error())
	}

	return C.CString("")
}

// returns 0 on success, 1 on failure.
//
//export guest
func guest() C.int {
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()

	db, err := cmdopts.DatabaseMeta(ctx)
	if err != nil {
		log.Println("failed to connect to db", err)
		return 1
	}
	defer db.Close()

	if err = identityssh.GuestLogin(ctx, db); err != nil {
		log.Println("failed guest login", err)
		return 1
	}

	return 0
}

//export ips
func ips() *C.char {
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	db, err := cmdopts.DatabaseMeta(ctx)
	if err != nil {
		log.Fatalln(err)
	}
	defer db.Close()

	results, err := cmdmeta.Hostnames(ctx, db)
	if err != nil {
		log.Fatalln(err)
	}

	encoded, err := json.Marshal(results)
	if err != nil {
		log.Fatalln(err)
	}

	return C.CString(string(encoded))
}

//export netmon_metered
func netmon_metered() C.int {
	if netmonx.Metered() {
		return 1
	}
	return 0
}

//export netmon_set_metered
func netmon_set_metered(b C.int) C.int {
	_b := b != 0
	netmonx.SetMetered(_b)
	return b
}

//export gsetenv
func gsetenv(key *C.char, value *C.char) {
	os.Setenv(C.GoString(key), C.GoString(value))
}

var (
	m    sync.Mutex
	wg   sync.WaitGroup
	done context.CancelFunc = func() {}
)

// stop cancels the running daemon (if any) and blocks until Main has fully returned.
// callers must hold m.
func stop() {
	done()
	wg.Wait()
	done = func() {}
}

//export egdaemon
func egdaemon(jsonargs *C.char, smoke C.int) {
	m.Lock()
	defer m.Unlock()

	var (
		mctx context.Context = context.Background()
		args []string
	)

	if err := json.Unmarshal([]byte(C.GoString(jsonargs)), &args); err != nil {
		log.Println("unable to decode daemon arguments", err)
		return
	}

	// replace any previously running instance.
	stop()

	if smoke != 0 {
		if err := cmdglobalmain.Main(mctx, args...); err != nil {
			log.Println("daemon exited", err)
		}
	} else {
		mctx, done = context.WithCancel(mctx)
		wg.Go(func() {
			if err := cmdglobalmain.Main(mctx, args...); err != nil {
				log.Println("daemon exited", err)
			}
		})
	}
}

//export logging
func logging() {
	redirectlogs()
}

//export checkpointdb
func checkpointdb() {
	// this method is to force checkpoint the database on system initialization.
	// this prevents a bunch of duckdb issues from impacting startup due to bad shutdowns.
	// DatabaseMeta also runs any pending goose migrations, which can take far longer than
	// a plain checkpoint, so the deadline must cover that too - a short timeout here cuts a
	// migration off mid-transaction, which duckdb surfaces as a compounded
	// "context deadline exceeded; sql: transaction has already been committed or rolled back" error.
	ctx, done := context.WithTimeout(context.Background(), 30*time.Second)
	defer done()
	db, err := cmdopts.DatabaseMeta(ctx)
	if err != nil {
		log.Println("failed to connect to database", err)
		return
	}
	defer db.Close()
}

//export xdg_dir_config
func xdg_dir_config() *C.char {
	cfg, err := os.UserConfigDir()
	if err != nil {
		log.Println("unable to determine config directory", err)
		cfg = filepath.Join(userHomeDir(), ".config")
	}
	return C.CString(cfg)
}

//export xdg_dir_cache
func xdg_dir_cache() *C.char {
	cache, err := os.UserCacheDir()
	if err != nil {
		log.Println("unable to determine cache directory", err)
		cache = filepath.Join(userHomeDir(), ".cache")
	}
	return C.CString(cache)
}

//export xdg_dir_data
func xdg_dir_data() *C.char {
	home := userHomeDir()
	data := envOrDefault("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	if runtime.GOOS == "darwin" {
		data = filepath.Join(home, "Documents")
	}
	return C.CString(data)
}

//export xdg_dir_download
func xdg_dir_download() *C.char {
	return C.CString(envOrDefault("XDG_DOWNLOAD_DIR", filepath.Join(userHomeDir(), "Downloads")))
}

//export xdg_relroot
func xdg_relroot() *C.char {
	return C.CString(userx.DefaultRelRoot())
}

//export validatecert
func validatecert(hostname *C.char, certData *C.uchar, certLen C.int) C.int {
	shostname := C.GoString(hostname)
	scert := C.GoBytes(unsafe.Pointer(certData), certLen)
	ctx, done := context.WithTimeout(context.Background(), time.Second)
	defer done()
	if err := authn.ValidateCertificate(ctx, shostname, scert); err != nil {
		log.Println(err)
		return 1
	}
	return 0
}

//export resetcerts
func resetcerts() C.int {
	if err := authn.ResetCertificates(); err != nil {
		log.Println(err)
		return 1
	}
	return 0
}

//export envfile_parse
func envfile_parse(content *C.char) *C.char {
	encoded, err := json.Marshal(envfile.Parse(C.GoString(content)))
	if err != nil {
		log.Println(err)
		return C.CString("[]")
	}
	return C.CString(string(encoded))
}

//export envfile_apply
func envfile_apply(content *C.char, editsjson *C.char) *C.char {
	var edits []envfile.Variable
	if err := json.Unmarshal([]byte(C.GoString(editsjson)), &edits); err != nil {
		log.Println(err)
		return C.CString(C.GoString(content))
	}

	return C.CString(envfile.Apply(C.GoString(content), edits))
}

//export parsable
func parsable(query *C.char) C.int {
	if retrovibedbindx.Parsable(C.GoString(query)) {
		return 1
	}
	return 0
}

//export local_device
func local_device() *C.char {
	encoded := errorsx.Zero(json.Marshal(meta.DaemonFromHost()))
	return C.CString(string(encoded))
}

func main() {}
