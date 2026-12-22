//go:build retrovibed && neural

package neurals

// -Bstatic/-Bdynamic wrapping forces predicttext to link statically without affecting other libs.
// Done here rather than CGO_LDFLAGS env to avoid Go repeating the flags once per CGo module.
// Darwin/iOS use dynamic linking (dylib) so -Bstatic/-Bdynamic (GNU ld only) are omitted.

// #cgo linux LDFLAGS: -Wl,-Bstatic -lpredicttext -Wl,-Bdynamic
// #cgo darwin ios LDFLAGS: -lpredicttext
// #include <stdlib.h>
// extern int predict_confidence(const char* model_path, const char* input, size_t seq_len, long long num_tokens, long long pad, long long bos, long long eos, char* output, size_t output_len, float* confidence, float* garbled);
import "C"

import (
	"fmt"
	"unsafe"
)

func predict(t *Text, input string) (res string, confidence float32, garbled float32, err error) {
	cModel := C.CString(t.model)
	defer C.free(unsafe.Pointer(cModel))
	cInput := C.CString(input)
	defer C.free(unsafe.Pointer(cInput))

	buf := make([]byte, t.outputLen)
	var c, g C.float
	ret := C.predict_confidence(
		cModel,
		cInput,
		C.size_t(t.seqLen),
		C.longlong(t.numTokens),
		C.longlong(t.pad),
		C.longlong(t.bos),
		C.longlong(t.eos),
		(*C.char)(unsafe.Pointer(&buf[0])),
		C.size_t(t.outputLen),
		&c,
		&g,
	)
	if ret != 0 {
		return "", ConfidenceUnknown, 0, fmt.Errorf("predict failed for %q", input)
	}

	return C.GoString((*C.char)(unsafe.Pointer(&buf[0]))), float32(c), float32(g), nil
}
