package extensions

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// At most two guest processes can consume resources across all hosts.
var workerSlots = make(chan struct{}, 2)

func runLogic(ctx context.Context, module []byte, position int32) (int32, error) {
	select {
	case workerSlots <- struct{}{}:
		defer func() { <-workerSlots }()
	default:
		return 0, ErrLogic
	}
	path, err := os.Executable()
	if err != nil {
		return 0, ErrLogic
	}
	deadline, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(deadline, path, "-extension-worker")
	cmd.Env = []string{"GOMEMLIMIT=32MiB", "GOMAXPROCS=1"}
	input := binary.LittleEndian.AppendUint32(nil, uint32(position))
	cmd.Stdin = io.MultiReader(bytes.NewReader(input), bytes.NewReader(module))
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil || out.Len() != 4 {
		return 0, ErrLogic
	}
	return int32(binary.LittleEndian.Uint32(out.Bytes())), nil
}

// Worker serves one request over inherited pipes. The host passes no account
// data or filesystem paths, and no WASI module or host functions are linked.
func Worker(in io.Reader, out io.Writer) int {
	data, err := io.ReadAll(io.LimitReader(in, maxLogic+5))
	if err != nil || len(data) < 4 || len(data) > maxLogic+4 {
		return 1
	}
	module := data[4:]
	if !validSections(module) {
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	config := wazero.NewRuntimeConfigInterpreter().
		WithCoreFeatures(api.CoreFeaturesV1).
		WithMemoryLimitPages(1).
		WithDebugInfoEnabled(false).
		WithCloseOnContextDone(true)
	runtime := wazero.NewRuntimeWithConfig(ctx, config)
	defer runtime.Close(context.Background())
	m, err := runtime.InstantiateWithConfig(ctx, module, wazero.NewModuleConfig().WithStartFunctions())
	if err != nil {
		return 1
	}
	f := m.ExportedFunction("score")
	if f == nil {
		return 1
	}
	values, err := f.Call(ctx, uint64(binary.LittleEndian.Uint32(data)))
	if err != nil || len(values) != 1 {
		return 1
	}
	if n, err := out.Write(binary.LittleEndian.AppendUint32(nil, uint32(values[0]))); err != nil || n != 4 {
		return 1
	}
	return 0
}

// ABI 1 admits a single score(i32) -> i32 function without locals, imports,
// memory, tables, globals or a start section. Reject allocation-heavy shapes
// before invoking the decoder. Wazero still validates the instruction body.
func validSections(b []byte) bool {
	if !bytes.HasPrefix(b, []byte("\x00asm\x01\x00\x00\x00")) {
		return false
	}
	b = b[8:]
	stage := 0
	for len(b) > 0 {
		id := b[0]
		size, n := binary.Uvarint(b[1:])
		if n < 1 || n > 5 || size > uint64(len(b)-n-1) {
			return false
		}
		payload := b[n+1 : n+1+int(size)]
		b = b[n+1+int(size):]
		if id == 0 {
			continue
		}
		switch stage {
		case 0:
			if id != 1 || !bytes.Equal(payload, []byte{1, 96, 1, 127, 1, 127}) {
				return false
			}
		case 1:
			if id != 3 || !bytes.Equal(payload, []byte{1, 0}) {
				return false
			}
		case 2:
			if id != 7 || !bytes.Equal(payload, []byte("\x01\x05score\x00\x00")) {
				return false
			}
		case 3:
			if id != 10 || len(payload) < 3 || payload[0] != 1 {
				return false
			}
			length, k := binary.Uvarint(payload[1:])
			if k < 1 || k > 5 || length < 1 || length != uint64(len(payload)-k-1) || payload[k+1] != 0 {
				return false
			}
		default:
			return false
		}
		stage++
	}
	return stage == 4
}
